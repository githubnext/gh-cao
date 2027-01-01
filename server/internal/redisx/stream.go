package redisx

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/internal/operational"

	"github.com/githubnext/gh-cao/server/internal/logger"
)

var streamLog = logger.New("cao:redis:stream")

// StreamMessage is one entry read from a Redis stream consumer group.
type StreamMessage struct {
	ID     string
	Fields map[string]string
}

var ErrStreamCapacity = operational.ErrCapacity

// StreamAdd appends an entry to a stream. Task streams must not use MAXLEN:
// Redis may trim pending entries, making consumer-group recovery impossible.
func (s *Store) StreamAdd(ctx context.Context, stream string, maxLength int64, fields map[string]string) (string, error) {
	if len(fields) == 0 {
		return "", errors.New("stream entries require at least one field")
	}
	arguments := []string{"XADD", s.Key(stream)}
	arguments = append(arguments, "*")
	for name, value := range fields {
		arguments = append(arguments, name, value)
	}
	value, err := s.Client.Do(ctx, arguments...)
	if err != nil {
		return "", err
	}
	return fmt.Sprint(value), nil
}

// StreamEnqueue atomically reserves debounce state and appends one task. The
// capacity check applies backpressure rather than trimming recoverable work.
func (s *Store) StreamEnqueue(
	ctx context.Context,
	stream, delayedKey, debounceKey string,
	debounceTTL time.Duration,
	maxLength int64,
	fields map[string]string,
) (bool, error) {
	if len(fields) == 0 {
		return false, errors.New("stream entries require at least one field")
	}
	script := `
	if ARGV[2] == "1" and redis.call("EXISTS", KEYS[3]) == 1 then
	  return 0
	end
	if ARGV[1] ~= "0" and redis.call("XLEN", KEYS[1]) + redis.call("ZCARD", KEYS[2]) >= tonumber(ARGV[1]) then
	  return -1
	end
	redis.call("XADD", KEYS[1], "*", unpack(ARGV, 4))
	if ARGV[2] == "1" then
	  redis.call("SET", KEYS[3], "1", "PX", ARGV[3])
	end
	return 1`
	arguments := appendStreamFields([]string{
		"EVAL", script, "3", s.Key(stream), s.Key(delayedKey), s.Key(debounceKey),
		strconv.FormatInt(maxLength, 10),
		"0",
		strconv.FormatInt(debounceTTL.Milliseconds(), 10),
	}, fields)
	if debounceKey != "" {
		arguments[7] = "1"
	}
	value, err := s.Client.Do(ctx, arguments...)
	if err != nil {
		return false, err
	}
	switch toInt64(value) {
	case -1:
		return false, ErrStreamCapacity
	case 0:
		return false, nil
	default:
		return true, nil
	}
}

// StreamEnqueueUnique atomically appends one durable stream entry per identity.
// The identity marker is retained so retries of historical enumeration cannot
// enqueue the same logical item twice.
func (s *Store) StreamEnqueueUnique(
	ctx context.Context, stream, identity string, maxLength int64, fields map[string]string,
) (bool, error) {
	if strings.TrimSpace(identity) == "" {
		return false, errors.New("unique stream entries require an identity")
	}
	if len(fields) == 0 {
		return false, errors.New("stream entries require at least one field")
	}
	identityHash := sha256.Sum256([]byte(stream + "\x00" + identity))
	identityKey := s.Key("stream-identity:" + hex.EncodeToString(identityHash[:]))
	script := `
	if redis.call("EXISTS", KEYS[2]) == 1 then return 0 end
	if ARGV[1] ~= "0" and redis.call("XLEN", KEYS[1]) >= tonumber(ARGV[1]) then return -1 end
	redis.call("XADD", KEYS[1], "*", unpack(ARGV, 2))
	redis.call("SET", KEYS[2], "1")
	return 1`
	arguments := appendStreamFields([]string{
		"EVAL", script, "2", s.Key(stream), identityKey, strconv.FormatInt(maxLength, 10),
	}, fields)
	value, err := s.Client.Do(ctx, arguments...)
	if err != nil {
		return false, err
	}
	switch toInt64(value) {
	case -1:
		return false, ErrStreamCapacity
	case 0:
		return false, nil
	default:
		return true, nil
	}
}

// DeliveryAdmission reports the durable outcome of an idempotent webhook
// admission.
type DeliveryAdmission = operational.DeliveryAdmission

const (
	DeliveryDuplicate = operational.DeliveryDuplicate
	DeliveryCoalesced = operational.DeliveryCoalesced
	DeliveryEnqueued  = operational.DeliveryEnqueued
)

// StreamEnqueueDelivery atomically deduplicates a GitHub delivery, applies
// repository debounce, and appends collection work.
func (s *Store) StreamEnqueueDelivery(
	ctx context.Context,
	delivery string,
	deliveryTTL time.Duration,
	stream, delayedKey, debounceKey string,
	debounceTTL time.Duration,
	maxLength int64,
	fields map[string]string,
) (DeliveryAdmission, error) {
	if len(fields) == 0 {
		return DeliveryDuplicate, errors.New("stream entries require at least one field")
	}
	script := `
	if redis.call("EXISTS", KEYS[1]) == 1 then
	  return 0
	end
	if ARGV[4] == "1" and redis.call("EXISTS", KEYS[3]) == 1 then
	  redis.call("SET", KEYS[1], "1", "PX", ARGV[1])
	  return 1
	end
	if ARGV[3] ~= "0" and redis.call("XLEN", KEYS[2]) + redis.call("ZCARD", KEYS[4]) >= tonumber(ARGV[3]) then
	  return -1
	end
	redis.call("XADD", KEYS[2], "*", unpack(ARGV, 5))
	if ARGV[4] == "1" then
	  redis.call("SET", KEYS[3], "1", "PX", ARGV[2])
	end
	redis.call("SET", KEYS[1], "1", "PX", ARGV[1])
	return 2`
	arguments := appendStreamFields([]string{
		"EVAL", script, "4", s.deliveryKey(delivery), s.Key(stream), s.Key(debounceKey), s.Key(delayedKey),
		strconv.FormatInt(deliveryTTL.Milliseconds(), 10),
		strconv.FormatInt(debounceTTL.Milliseconds(), 10),
		strconv.FormatInt(maxLength, 10),
		map[bool]string{true: "1", false: "0"}[debounceKey != ""],
	}, fields)
	value, err := s.Client.Do(ctx, arguments...)
	if err != nil {
		return DeliveryDuplicate, err
	}
	result := toInt64(value)
	if result == -1 {
		return DeliveryDuplicate, ErrStreamCapacity
	}
	switch result {
	case 0:
		return DeliveryDuplicate, nil
	case 1:
		return DeliveryCoalesced, nil
	case 2:
		return DeliveryEnqueued, nil
	default:
		return DeliveryDuplicate, errors.New("unexpected delivery admission response")
	}
}

// StreamScheduleAndAck durably parks a task before acknowledging its stream
// entry, so delayed work does not occupy a worker or block ready stream work.
func (s *Store) StreamScheduleAndAck(
	ctx context.Context,
	source, group, messageID, delayedKey string,
	dueAtMillis int64,
	member string,
) error {
	script := `
	local pending = redis.call("XPENDING", KEYS[1], ARGV[1], ARGV[2], ARGV[2], 1)
	if #pending == 0 then return 0 end
	redis.call("ZADD", KEYS[2], ARGV[3], ARGV[4])
	local acked = redis.call("XACK", KEYS[1], ARGV[1], ARGV[2])
	if acked == 1 then redis.call("XDEL", KEYS[1], ARGV[2]) end
	return acked`
	_, err := s.Client.Do(ctx, "EVAL", script, "2", s.Key(source), s.Key(delayedKey),
		group, messageID, strconv.FormatInt(dueAtMillis, 10), member)
	return err
}

// StreamPromoteDue moves scheduled entries into the ready stream atomically.
func (s *Store) StreamPromoteDue(
	ctx context.Context, delayedKey, stream string, nowMillis int64, count int,
) (int64, error) {
	if count <= 0 {
		return 0, nil
	}
	script := `
	local members = redis.call("ZRANGEBYSCORE", KEYS[1], "-inf", ARGV[1], "LIMIT", 0, ARGV[2])
	for _, member in ipairs(members) do
	  local entry = cjson.decode(member)
	  local fields = {KEYS[2], "*"}
	  for _, field in ipairs(entry.fields) do
	    table.insert(fields, field)
	  end
	  redis.call("XADD", unpack(fields))
	  redis.call("ZREM", KEYS[1], member)
	end
	return #members`
	value, err := s.Client.Do(ctx, "EVAL", script, "2", s.Key(delayedKey), s.Key(stream),
		strconv.FormatInt(nowMillis, 10), strconv.Itoa(count))
	if err != nil {
		return 0, err
	}
	return toInt64(value), nil
}

// SortedSetLength reports the number of durable scheduled members.
func (s *Store) SortedSetLength(ctx context.Context, key string) (int64, error) {
	value, err := s.Client.Do(ctx, "ZCARD", s.Key(key))
	if err != nil {
		return 0, err
	}
	return toInt64(value), nil
}

// StreamReplaceAndAck atomically persists a replacement entry before
// acknowledging and deleting the original.
func (s *Store) StreamReplaceAndAck(
	ctx context.Context,
	source, group, messageID, destination string,
	destinationMaxLength int64,
	fields map[string]string,
) error {
	if len(fields) == 0 {
		return errors.New("stream entries require at least one field")
	}
	script := `
	local pending = redis.call("XPENDING", KEYS[1], ARGV[1], ARGV[2], ARGV[2], 1)
	if #pending == 0 then return 0 end
	if ARGV[3] ~= "0" then
	  redis.call("XADD", KEYS[2], "MAXLEN", ARGV[3], "*", unpack(ARGV, 4))
	else
	  redis.call("XADD", KEYS[2], "*", unpack(ARGV, 4))
	end
	local acked = redis.call("XACK", KEYS[1], ARGV[1], ARGV[2])
	if acked == 1 then redis.call("XDEL", KEYS[1], ARGV[2]) end
	return acked`
	arguments := appendStreamFields([]string{
		"EVAL", script, "2", s.Key(source), s.Key(destination), group, messageID,
		strconv.FormatInt(destinationMaxLength, 10),
	}, fields)
	_, err := s.Client.Do(ctx, arguments...)
	return err
}

// StreamAckAndDelete removes completed work only after consumer-group ACK.
func (s *Store) StreamAckAndDelete(ctx context.Context, stream, group, messageID string) error {
	if messageID == "" {
		return nil
	}
	script := `
	local acked = redis.call("XACK", KEYS[1], ARGV[1], ARGV[2])
	if acked == 1 then redis.call("XDEL", KEYS[1], ARGV[2]) end
	return acked`
	_, err := s.Client.Do(ctx, "EVAL", script, "1", s.Key(stream), group, messageID)
	return err
}

func appendStreamFields(arguments []string, fields map[string]string) []string {
	output := make([]string, len(arguments)) //nolint:prealloc // Field counts are untrusted; avoid capacity arithmetic overflow.
	copy(output, arguments)
	for name, value := range fields {
		output = append(output, name, value)
	}
	return output
}

func (s *Store) deliveryKey(delivery string) string {
	sum := sha256.Sum256([]byte(delivery))
	return s.Key("github-delivery:" + hex.EncodeToString(sum[:]))
}

// StreamEnsureGroup creates a consumer group, tolerating an existing one.
func (s *Store) StreamEnsureGroup(ctx context.Context, stream, group string) error {
	_, err := s.Client.Do(ctx, "XGROUP", "CREATE", s.Key(stream), group, "0", "MKSTREAM")
	if err != nil && isBusyGroup(err) {
		return nil
	}
	return err
}

// StreamRead reads undelivered entries for one consumer in a group.
func (s *Store) StreamRead(
	ctx context.Context,
	stream, group, consumer string,
	count int,
	block time.Duration,
) ([]StreamMessage, error) {
	arguments := []string{"XREADGROUP", "GROUP", group, consumer, "COUNT", strconv.Itoa(count)}
	if block > 0 {
		arguments = append(arguments, "BLOCK", strconv.FormatInt(block.Milliseconds(), 10))
	}
	arguments = append(arguments, "STREAMS", s.Key(stream), ">")
	value, err := s.Client.Do(ctx, arguments...)
	if err != nil || value == nil {
		return nil, err
	}
	streams, ok := value.([]any)
	if !ok {
		return nil, errors.New("unexpected XREADGROUP response")
	}
	var messages []StreamMessage
	for _, entry := range streams {
		pair, ok := entry.([]any)
		if !ok || len(pair) != 2 {
			continue
		}
		parsed, err := parseStreamEntries(pair[1])
		if err != nil {
			return nil, err
		}
		messages = append(messages, parsed...)
	}
	return messages, nil
}

// StreamAck acknowledges processed entries.
func (s *Store) StreamAck(ctx context.Context, stream, group string, ids ...string) error {
	if len(ids) == 0 {
		return nil
	}
	arguments := append([]string{"XACK", s.Key(stream), group}, ids...)
	_, err := s.Client.Do(ctx, arguments...)
	return err
}

// StreamClaim reclaims entries abandoned by a consumer that stopped, so a
// worker that dies mid-task does not strand its repository.
func (s *Store) StreamClaim(
	ctx context.Context,
	stream, group, consumer string,
	minIdle time.Duration,
	start string,
	count int,
) ([]StreamMessage, string, error) {
	if start == "" {
		start = "0-0"
	}
	value, err := s.Client.Do(ctx, "XAUTOCLAIM", s.Key(stream), group, consumer,
		strconv.FormatInt(minIdle.Milliseconds(), 10), start, "COUNT", strconv.Itoa(count))
	if err != nil || value == nil {
		return nil, "0-0", err
	}
	response, ok := value.([]any)
	if !ok || len(response) < 2 {
		return nil, "0-0", errors.New("unexpected XAUTOCLAIM response")
	}
	cursor := fmt.Sprint(response[0])
	messages, err := parseStreamEntries(response[1])
	if err != nil {
		return nil, "0-0", err
	}
	return messages, cursor, nil
}

// StreamLength reports the stream depth used as the worker scaling signal.
func (s *Store) StreamLength(ctx context.Context, stream string) (int64, error) {
	value, err := s.Client.Do(ctx, "XLEN", s.Key(stream))
	if err != nil {
		return 0, err
	}
	return toInt64(value), nil
}

// StreamPending reports how many entries a group has delivered but not
// acknowledged.
func (s *Store) StreamPending(ctx context.Context, stream, group string) (int64, error) {
	value, err := s.Client.Do(ctx, "XPENDING", s.Key(stream), group)
	if err != nil {
		if isNoGroup(err) {
			return 0, nil
		}
		return 0, err
	}
	summary, ok := value.([]any)
	if !ok || len(summary) == 0 {
		return 0, nil
	}
	return toInt64(summary[0]), nil
}

// StreamOldestPendingAge reports how long the oldest leased entry has remained
// unacknowledged.
func (s *Store) StreamOldestPendingAge(ctx context.Context, stream, group string) (time.Duration, error) {
	value, err := s.Client.Do(ctx, "XPENDING", s.Key(stream), group, "-", "+", "1")
	if err != nil {
		if isNoGroup(err) {
			return 0, nil
		}
		return 0, err
	}
	entries, ok := value.([]any)
	if !ok || len(entries) == 0 {
		return 0, nil
	}
	entry, ok := entries[0].([]any)
	if !ok || len(entry) < 3 {
		return 0, errors.New("unexpected XPENDING response")
	}
	id := fmt.Sprint(entry[0])
	milliseconds, _, found := strings.Cut(id, "-")
	if !found {
		return 0, errors.New("unexpected pending message ID")
	}
	enqueuedAt, err := strconv.ParseInt(milliseconds, 10, 64)
	if err != nil {
		return 0, errors.New("unexpected pending message ID")
	}
	age := time.Since(time.UnixMilli(enqueuedAt))
	if age < 0 {
		return 0, nil
	}
	return age, nil
}

// SetAdd adds members to a set and reports how many were new.
func (s *Store) SetAdd(ctx context.Context, key string, members ...string) (int64, error) {
	if len(members) == 0 {
		return 0, nil
	}
	value, err := s.Client.Do(ctx, append([]string{"SADD", s.Key(key)}, members...)...)
	if err != nil {
		return 0, err
	}
	return toInt64(value), nil
}

// SetRemove removes members from a set.
func (s *Store) SetRemove(ctx context.Context, key string, members ...string) error {
	if len(members) == 0 {
		return nil
	}
	_, err := s.Client.Do(ctx, append([]string{"SREM", s.Key(key)}, members...)...)
	return err
}

// SetContains reports set membership.
func (s *Store) SetContains(ctx context.Context, key, member string) (bool, error) {
	value, err := s.Client.Do(ctx, "SISMEMBER", s.Key(key), member)
	if err != nil {
		return false, err
	}
	return toInt64(value) == 1, nil
}

// SetCount reports set cardinality.
func (s *Store) SetCount(ctx context.Context, key string) (int64, error) {
	value, err := s.Client.Do(ctx, "SCARD", s.Key(key))
	if err != nil {
		return 0, err
	}
	return toInt64(value), nil
}

// SetScan walks a set by cursor so enumeration of a very large enrollment set
// never blocks Redis on a single command.
func (s *Store) SetScan(ctx context.Context, key, cursor string, count int) ([]string, string, error) {
	if cursor == "" {
		cursor = "0"
	}
	value, err := s.Client.Do(ctx, "SSCAN", s.Key(key), cursor, "COUNT", strconv.Itoa(count))
	if err != nil {
		return nil, "0", err
	}
	response, ok := value.([]any)
	if !ok || len(response) != 2 {
		return nil, "0", errors.New("unexpected SSCAN response")
	}
	members, err := Strings(response[1])
	if err != nil {
		return nil, "0", err
	}
	return members, fmt.Sprint(response[0]), nil
}

// HashSet writes one hash field.
func (s *Store) HashSet(ctx context.Context, key, field, value string) error {
	_, err := s.Client.Do(ctx, "HSET", s.Key(key), field, value)
	return err
}

// HashGet reads one hash field, returning an empty string when absent.
func (s *Store) HashGet(ctx context.Context, key, field string) (string, error) {
	value, err := s.Client.Do(ctx, "HGET", s.Key(key), field)
	if err != nil || value == nil {
		return "", err
	}
	return fmt.Sprint(value), nil
}

// HashDelete removes one hash field.
func (s *Store) HashDelete(ctx context.Context, key, field string) error {
	_, err := s.Client.Do(ctx, "HDEL", s.Key(key), field)
	return err
}

// MarkOnce sets a key only when absent, reporting whether this caller won. It
// is the debounce and idempotence primitive for collection tasks.
func (s *Store) MarkOnce(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	value, err := s.Client.Do(ctx, "SET", s.Key(key), "1", "NX", "PX",
		strconv.FormatInt(ttl.Milliseconds(), 10))
	if err != nil {
		return false, err
	}
	return value != nil && fmt.Sprint(value) == "OK", nil
}

// Clear removes a key.
func (s *Store) Clear(ctx context.Context, key string) error {
	_, err := s.Client.Do(ctx, "DEL", s.Key(key))
	return err
}

func parseStreamEntries(value any) ([]StreamMessage, error) {
	if value == nil {
		return nil, nil
	}
	entries, ok := value.([]any)
	if !ok {
		return nil, errors.New("unexpected stream entry list")
	}
	messages := make([]StreamMessage, 0, len(entries))
	for _, entry := range entries {
		parts, ok := entry.([]any)
		if !ok || len(parts) != 2 {
			continue
		}
		fields, err := Strings(parts[1])
		if err != nil {
			return nil, err
		}
		message := StreamMessage{ID: fmt.Sprint(parts[0]), Fields: map[string]string{}}
		for index := 0; index+1 < len(fields); index += 2 {
			message.Fields[fields[index]] = fields[index+1]
		}
		messages = append(messages, message)
	}
	return messages, nil
}

func toInt64(value any) int64 {
	switch typed := value.(type) {
	case int64:
		return typed
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		return 0
	}
}

func isBusyGroup(err error) bool {
	var response redisResponseError
	return errors.As(err, &response) && len(response.message) >= 9 && response.message[:9] == "BUSYGROUP"
}

// isNoSuchKey reports the XINFO reply for a stream that was never created.
func isNoSuchKey(err error) bool {
	var response redisResponseError
	return errors.As(err, &response) && strings.HasPrefix(response.message, "ERR no such key")
}

func isNoGroup(err error) bool {
	var response redisResponseError
	return errors.As(err, &response) && len(response.message) >= 7 && response.message[:7] == "NOGROUP"
}

// StreamBacklog reports how many entries a consumer group has never been
// delivered.
//
// Stream length is not backlog: acknowledged entries stay in the stream until
// it is trimmed. The group's lag is the number that reflects outstanding work,
// which is what status reporting and autoscaling need.
func (s *Store) StreamBacklog(ctx context.Context, stream, group string) (int64, error) {
	value, err := s.Client.Do(ctx, "XINFO", "GROUPS", s.Key(stream))
	if err != nil {
		if isNoGroup(err) || isNoSuchKey(err) {
			return 0, nil
		}
		return 0, err
	}
	groups, ok := value.([]any)
	if !ok {
		return 0, nil
	}
	backlog, lagKnown, found := findGroupBacklog(groups, group)
	if found && !lagKnown {
		// Redis reports lag as nil when it cannot be determined exactly, for
		// example after entries were trimmed. This is worth observing because
		// the caller silently receives the pending-count fallback instead of
		// an exact figure.
		streamLog.Printf("stream backlog lag unknown, using pending fallback group=%q", group)
	}
	return backlog, nil
}

// findGroupBacklog scans XINFO GROUPS entries for group and returns its
// backlog count. It is a pure function so the property-parsing and the
// lag/pending fallback decision are testable without a fake Redis reply.
//
// Unacknowledged entries are the fail-closed fallback for an unknown lag:
// reporting zero would hide real work.
func findGroupBacklog(groups []any, group string) (backlog int64, lagKnown bool, found bool) {
	for _, entry := range groups {
		fields, ok := entry.([]any)
		if !ok {
			continue
		}
		properties := map[string]any{}
		for index := 0; index+1 < len(fields); index += 2 {
			name, ok := fields[index].(string)
			if !ok {
				if raw, isBytes := fields[index].([]byte); isBytes {
					name = string(raw)
				} else {
					continue
				}
			}
			properties[name] = fields[index+1]
		}
		if groupName(properties["name"]) != group {
			continue
		}
		if properties["lag"] == nil {
			return toInt64(properties["pending"]), false, true
		}
		return toInt64(properties["lag"]), true, true
	}
	return 0, false, false
}

func groupName(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	default:
		return ""
	}
}
