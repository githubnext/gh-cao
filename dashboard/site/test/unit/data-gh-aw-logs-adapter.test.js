import { readFileSync, readdirSync } from 'node:fs';
import { join, relative, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { adaptCachedGhAwJsonl, adaptCachedGhAwJsonlStream, adaptGhAwLogs } from '../../src/data/adapters/gh-aw-logs.js';
import { relationshipErrors } from '../../src/data/model/schema.js';
import { normalize } from '../../src/data/normalize/index.js';

const fixtureRoot = resolve('test/fixtures/gh-aw-logs');

/** @param {string} directory */
function files(directory) {
  return readdirSync(directory, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith('.jsonl'))
    .map((entry) => {
      const filePath = join(entry.parentPath, entry.name);
      return {
        path: relative(fixtureRoot, filePath),
        content: readFileSync(filePath, 'utf8')
      };
    });
}

describe('gh-aw logs adapter', () => {
  it('preserves same-attempt credit enrichment in either input order without leaking it to reruns', () => {
    const run = {
      run_id: 303, run_attempt: 1, organization: 'octo', repository: 'octo/api', workflow_name: 'Worker',
      workflow_path: '.github/workflows/worker.lock.yml', status: 'completed', conclusion: 'success',
      created_at: '2026-10-01T00:00:00Z', updated_at: '2026-10-01T00:01:00Z'
    };
    const measured = { ...run, token_usage_summary: { total_aic: 2.5, total_input_tokens: 100 } };
    const sparse = { ...run, updated_at: '2026-10-01T00:02:00Z', token_usage_summary: null };
    const adapt = (/** @type {Record<string, unknown>[]} */ runs) => normalize(adaptCachedGhAwJsonl(
      runs.map((value) => JSON.stringify({ schema_version: 2, kind: 'run', run: value })).join('\n')
    ).observations).runs[0];
    for (const records of [[measured, sparse], [sparse, measured],
      [measured, { ...sparse, token_usage_summary: {} }],
      [measured, { ...sparse, token_usage_summary: { total_aic: null } }]]) {
      expect(adapt(records)).toMatchObject({ aicTotal: 2.5, inputTokens: 100 });
    }
    expect(adapt([measured, { ...sparse, run_attempt: 2 }])).toMatchObject({
      attempt: 2, aicTotal: null, inputTokens: null
    });
    expect(adapt([measured, { ...sparse, token_usage_summary: { total_aic: 0 } }]).aicTotal).toBe(0);
    for (const aic of [0, 1.25]) {
      for (const token_usage_summary of [null, {}, { total_aic: null }]) {
        const corrected = { ...sparse, aic, token_usage_summary };
        for (const records of [[measured, corrected], [corrected, measured]]) {
          expect(adapt(records)).toMatchObject({ aicTotal: aic, inputTokens: 100 });
        }
      }
      const corrected = { ...sparse, token_usage: { total_aic: aic } };
      expect(adapt([measured, corrected])).toMatchObject({ aicTotal: aic, inputTokens: 100 });
    }
    expect(adapt([measured, {
      ...sparse, aic: 5, token_usage_summary: { total_aic: 1.25 }
    }]).aicTotal).toBe(1.25);
    const mixed = [
      { schema_version: 2, kind: 'run', run: {
        ...measured, tool_calls: [{ tool: 'report_incomplete', server: 'safeoutputs', status: 'incomplete' }]
      } },
      {
        schema_version: 2, kind: 'workflow_runs',
        request: { host: 'github.com', repository: 'octo/api', args: ['run', 'list'] },
        payload: [{
          databaseId: 303, attempt: 2, workflowName: 'Worker', status: 'completed',
          conclusion: 'success', createdAt: run.created_at, updatedAt: sparse.updated_at
        }]
      }
    ];
    const rerun = normalize(adaptCachedGhAwJsonl(mixed.map(value => JSON.stringify(value)).join('\n')).observations).runs[0];
    expect(rerun).toMatchObject({ attempt: 2, aicTotal: null, inputTokens: null });
    expect(rerun).not.toHaveProperty('terminalOutcome');
  });

  it('preserves declared cadence and rejects invalid cadence without inventing legacy metadata', () => {
    const envelope = {
      schema_version: 2, kind: 'operational_value',
      operational_value: {
        repository: 'octo/api', timestamp: '2026-10-14T00:00:00Z',
        campaign: 'custom', value_id: 'worker.remaining', value: 4,
        metric_unit: 'alerts', cadence_days: 2.5
      }
    };
    const adapt = (/** @type {Record<string, unknown>} */ value) => adaptCachedGhAwJsonl(JSON.stringify({
      ...envelope, operational_value: value
    }));
    const observations = adapt(envelope.operational_value);
    expect(observations.observations.find((row) => row.kind === 'operational-value')?.data['cadence-days']).toBe(2.5);
    const { cadence_days: omitted, ...legacy } = envelope.operational_value;
    expect(omitted).toBe(2.5);
    expect(adapt(legacy).observations.find((row) => row.kind === 'operational-value')?.data).not.toHaveProperty('cadence-days');
    for (const cadence_days of [0, -1, null, '7']) {
      expect(() => adapt({ ...envelope.operational_value, cadence_days })).toThrow('cadence_days must be a positive finite number');
    }
  });

  it('preserves complete period proof and explicit unavailable assessments without coercing invalid metadata', () => {
    const value = {
      repository: 'octo/api', timestamp: '2026-09-24T10:00:00Z', campaign: 'custom',
      value_id: 'worker.remaining', value: null, maturity_status: 'unavailable',
      window_start: '2026-09-17T10:00:00Z', window_end: '2026-09-24T10:00:00Z',
      measurement_kind: 'interval', coverage_status: 'missing', missing_reason: 'source-inaccessible',
      population_digest: 'a'.repeat(64), evidence_digest: 'b'.repeat(64), eligible_count: 0
    };
    const adapt = (/** @type {Record<string, unknown>} */ record) => adaptCachedGhAwJsonl(JSON.stringify({
      schema_version: 2, kind: 'operational_value', operational_value: record
    }));
    expect(adapt(value).observations.find(row => row.kind === 'operational-value')?.data).toMatchObject({
      value: null, 'maturity-status': 'unavailable', 'coverage-status': 'missing',
      'window-start': '2026-09-17T10:00:00.000Z', 'window-end': '2026-09-24T10:00:00.000Z',
      'measurement-kind': 'interval', 'missing-reason': 'source-inaccessible', 'eligible-count': 0,
      'population-digest': 'a'.repeat(64), 'evidence-digest': 'b'.repeat(64)
    });
    for (const changes of [
      { window_start: null }, { window_end: '2026-09-25T10:00:00Z' },
      { window_start: value.window_end }, { measurement_kind: ['interval'] },
      { coverage_status: ['complete'] }, { eligible_count: -1 }, { eligible_count: 1.5 },
      { population_digest: 'A'.repeat(64) }, { evidence_digest: null }, { missing_reason: '' },
      { maturity_status: 'matured' }, { rollup_numerator: 0, rollup_denominator: 1 }
    ]) {
      expect(() => adapt({ ...value, ...changes })).toThrow();
    }
    expect(adapt({ ...value, value: 0, maturity_status: 'matured', coverage_status: 'complete' })
      .observations.find(row => row.kind === 'operational-value')?.data.value).toBe(0);
  });

  it('rejects malformed evaluator fingerprints and preserves valid or absent legacy metadata', () => {
    const value = {
      repository: 'octo/api', timestamp: '2026-10-14T00:00:00Z',
      campaign: 'custom', value_id: 'worker.remaining', value: 4
    };
    const adapt = (/** @type {Record<string, unknown>} */ operational_value) => adaptCachedGhAwJsonl(JSON.stringify({
      schema_version: 2, kind: 'operational_value', operational_value
    }));
    expect(adapt(value).observations.find(row => row.kind === 'operational-value')?.data['evaluator-digest']).toBeUndefined();
    const digest = 'a'.repeat(64);
    expect(adapt({ ...value, evaluator_digest: digest }).observations
      .find(row => row.kind === 'operational-value')?.data['evaluator-digest']).toBe(digest);
    for (const evaluator_digest of [
      null, 64, {}, [digest], '', 'a'.repeat(63), 'A'.repeat(64), 'g'.repeat(64)
    ]) {
      expect(() => adapt({ ...value, evaluator_digest })).toThrow('evaluator_digest must be a SHA-256 fingerprint');
    }
  });

  it('splits agent, tool, and firewall JSONL into run-linked tables', () => {
    const context = JSON.parse(readFileSync(join(fixtureRoot, 'context.json'), 'utf8'));
    const adapted = adaptGhAwLogs({ ...context, files: files(fixtureRoot) });
    const batch = normalize(adapted.observations);

    expect(relationshipErrors(batch)).toEqual([]);
    expect([...batch.domains, ...batch.tools, ...batch.audits]
      .every((record) => record.runId === 'github:run:githubnext/gh-cao:303')).toBe(true);
    expect(batch.domains.map((record) => record.type)).toEqual(['firewall.http_access']);
    expect(batch.tools.map((record) => record.type)).toEqual([
      'mcp.tool_call', 'tool.execution_start', 'tool.execution_complete'
    ]);
    expect(batch.audits.map((record) => record.type)).toEqual(['user.message', 'assistant.message']);
    expect(batch.tools.filter((record) => record.correlationId === 'call-1')).toHaveLength(3);
  });

  it('stores gateway-denied tool calls in the tools table', () => {
    const context = JSON.parse(readFileSync(join(fixtureRoot, 'context.json'), 'utf8'));
    const content = [
      { timestamp: '2026-09-09T04:00:02Z', type: 'DIFC_FILTERED', server_name: 'github', tool_name: 'get_file' },
      { timestamp: '2026-09-09T04:00:03Z', type: 'GUARD_POLICY_BLOCKED', server_name: 'github', tool_name: 'create_issue' }
    ].map((record) => JSON.stringify(record)).join('\n');

    const batch = normalize(adaptGhAwLogs({
      ...context,
      files: [{ path: 'run-303/mcp-logs/gateway.jsonl', content }]
    }).observations);

    expect(batch.tools.map((record) => record.type)).toEqual(['mcp.difc.filtered', 'mcp.guard.blocked']);
    expect(batch.audits).toEqual([]);
  });

  it('maps cached raw runs and agentic runs into unified runs and events', () => {
    const content = [
      {
        schema_version: 2,
        kind: 'workflow_runs',
        request: {
          host: 'github.com',
          repository: 'githubnext/gh-cao',
          args: ['run', 'list']
        },
        payload: [{
          databaseId: 303,
          attempt: 1,
          number: 7,
          workflowName: 'Dashboard',
          displayTitle: 'Dashboard worker · github/gh-aw · live',
          event: 'workflow_dispatch',
          status: 'completed',
          conclusion: 'success',
          headBranch: 'main',
          headSha: 'abc123',
          createdAt: '2026-09-09T03:59:00Z',
          startedAt: '2026-09-09T04:00:00Z',
          updatedAt: '2026-09-09T04:01:00Z',
          url: 'https://github.com/githubnext/gh-cao/actions/runs/303'
        }]
      },
      {
        schema_version: 2,
        kind: 'token_efficiency_run_context',
        run: {
          run_id: 303,
          run_attempt: '1',
          organization: 'githubnext',
          repository: 'githubnext/gh-cao',
          workflow_name: 'Dashboard',
          workflow_path: '.github/workflows/dashboard.md',
          display_title: 'Dashboard worker · github/gh-aw · live',
          event: 'workflow_dispatch',
          status: 'completed',
          conclusion: 'success',
          classification: 'success',
          created_at: '2026-09-09T03:59:00Z',
          started_at: '2026-09-09T04:00:00Z',
          updated_at: '2026-09-09T04:01:00Z',
          token_usage_summary: {
            total_aic: 2.5,
            total_input_tokens: 100,
            total_output_tokens: 20,
            total_cache_read_tokens: 10,
            total_cache_write_tokens: 5,
            by_model: { 'gpt-5.4': { reasoning_tokens: 15 } }
          },
          tool_calls: [{ tool: 'report_incomplete', server: 'safeoutputs', status: 'incomplete' }],
          job_details: [{
            id: 404,
            name: 'agent',
            status: 'completed',
            conclusion: 'success',
            started_at: '2026-09-09T04:00:00Z',
            completed_at: '2026-09-09T04:01:00Z'
          }],
          mcp_tool_usage: {
            tool_calls: [{
              tool_call_id: 'call-7',
              timestamp: '2026-09-09T04:00:15Z',
              server_name: 'github',
              tool_name: 'get_file',
              input_size: 42,
              output_size: 128,
              status: 'success'
            }]
          },
          agentic_assessments: [{
            kind: 'deterministic',
            severity: 'low',
            summary: 'Stable result'
          }]
        }
      },
      {
        schema_version: 2,
        kind: 'run',
        run: {
          run_id: 303,
          run_attempt: '1',
          organization: 'githubnext',
          repository: 'githubnext/gh-cao',
          workflow_name: 'Dashboard',
          workflow_path: '.github/workflows/dashboard.md',
          display_title: 'Build dashboard',
          event: 'workflow_dispatch',
          status: 'completed',
          conclusion: 'success',
          classification: 'success',
          created_at: '2026-09-09T03:59:00Z',
          started_at: '2026-09-09T04:00:00Z',
          updated_at: '2026-09-09T04:01:00Z',
          token_usage_summary: {
            total_aic: 2.5,
            total_input_tokens: 100,
            total_output_tokens: 20,
            total_cache_read_tokens: 10,
            total_cache_write_tokens: 5,
            by_model: { 'gpt-5.4': { reasoning_tokens: 15 } }
          },
          job_details: [{
            id: 404,
            name: 'agent',
            status: 'completed',
            conclusion: 'success',
            started_at: '2026-09-09T04:00:00Z',
            completed_at: '2026-09-09T04:01:00Z'
          }],
          audit_path: '/tmp/run-303/audit.json',
          audit: {
            mcp_tool_usage: {
              tool_calls: [{
                tool_call_id: 'call-7',
                timestamp: '2026-09-09T04:00:15Z',
                server_name: 'github',
                tool_name: 'get_file',
                input_size: 42,
                output_size: 128,
                status: 'success'
              }]
            },
            key_findings: [{ code: 'high_token_usage', title: 'Slow response', severity: 'medium' }],
            missing_tools: [{ tool: 'search', timestamp: '2026-09-09T04:00:20Z' }],
            skill_activations: [{
              name: 'review',
              status: 'success',
              source: 'usage_summary',
              invocation_count: 3,
              failed_count: 1,
              timestamp: '2026-09-09T04:00:30Z'
            }],
            gateway_steering_events: [
              {
                type: 'token_steering',
                message: '[AWF TOKEN WARNING] 90% of the AI credit budget is used.',
                timestamp: '2026-09-09T04:00:35Z'
              },
              {
                type: 'timeout_steering',
                message: '[AWF TIME WARNING] 2 minutes remain before the workflow times out.',
                timestamp: '2026-09-09T04:00:40Z'
              }
            ],
            created_items: [{
              type: 'create_issue',
              url: 'https://github.com/githubnext/gh-cao/issues/42',
              number: 42,
              repo: 'githubnext/gh-cao',
              timestamp: '2026-09-09T04:00:45Z'
            }]
          },
          firewall_analysis: {
            requests_by_domain: {
              'api.github.com:443': { allowed: 3, blocked: 1 },
              'objects.githubusercontent.com:443': { allowed: 2, blocked: 0 }
            }
          },
          friction: {
            measurement_state: 'statistical',
            canonical_unit: 'aic',
            total_events: 2,
            total_occurrences: 3,
            counted_occurrences: 2,
            suppressed_occurrences: 1,
            cost: {
              aic: 0.25,
              tokens: { input: 10, output: 5, total: 15 },
              turns: 1,
              tool_calls: 2,
              latency_ms: 250
            },
            total_run_aic: 2.5,
            friction_ratio: 0.1
          },
          agent_id: '',
          agent_version: '',
          model_id: '',
          engine_id: '',
          model: '',
          aw_info: {
            engine_id: 'copilot',
            engine_name: 'GitHub Copilot CLI',
            model: 'gpt-5.4',
            agent_version: '1.0.83',
            version: '1.0.83',
            cli_version: 'v0.89.4',
            workflow_name: 'Dashboard',
            staged: false,
            cache_memory: true,
            created_at: '2026-09-09T03:59:00Z',
            awf_version: 'v0.28.15'
          }
        }
      },
      {
        schema_version: 2,
        kind: 'safe_output_item',
        safe_output: {
          run_id: 303,
          type: 'create_pull_request',
          url: 'https://github.com/githubnext/gh-cao/pull/43',
          number: 43,
          repo: 'githubnext/gh-cao',
          timestamp: '2026-09-09T04:00:50Z'
        }
      },
      {
        schema_version: 2,
        kind: 'safe_output_item',
        safe_output: {
          run_id: 303,
          type: 'create_issue',
          temporaryId: 'draft-issue',
          timestamp: '2026-09-09T04:00:52Z'
        }
      },
      {
        schema_version: 2,
        kind: 'safe_output_item',
        safe_output: {
          run_id: 303,
          type: 'report_incomplete',
          reason: 'Required vulnerability-alert evidence was unavailable.',
          details: 'Verbose diagnostic evidence that must not become the event summary.',
          timestamp: '2026-09-09T04:00:55Z'
        }
      },
      {
        schema_version: 2,
        kind: 'github_api_rate_limit',
        rate_limit: {
          host: 'github.com',
          start: { limit: 15000, remaining: 15000, reset: 1, used: 0 },
          end: { limit: 15000, remaining: 14990, reset: 2, used: 10 }
        }
      }
    ].map((record) => JSON.stringify(record)).join('\n');
    const adapted = adaptCachedGhAwJsonl(content, {
      context: JSON.parse(readFileSync(join(fixtureRoot, 'context.json'), 'utf8'))
    });

    const batch = normalize(adapted.observations);

    expect(adapted).toMatchObject({
      records: 7,
      rawPayloadRecords: 1,
      rawRuns: 1,
      agenticRuns: 1,
      safeOutputItems: 3,
      mappedSafeOutputItems: 3,
      rateLimits: 1,
      mappedRateLimits: 1
    });
    expect(relationshipErrors(batch)).toEqual([]);
    expect(batch.runs).toEqual([
      expect.objectContaining({
        id: 'github:run:githubnext/gh-cao:303',
        workflowPath: '.github/workflows/dashboard.md',
        targetRepository: 'github/gh-aw',
        rolloutMode: 'live',
        terminalOutcome: 'report_incomplete',
        terminalOutcomeDetail: 'The agent reported that required evidence or access was unavailable.',
        aicTotal: 2.5,
        inputTokens: 100,
        outputTokens: 20,
        cacheReadTokens: 10,
        cacheWriteTokens: 5,
        reasoningTokens: 15,
        agentId: 'copilot',
        agentVersion: '1.0.83',
        modelId: 'gpt-5.4',
        ghAwVersion: 'v0.89.4',
        engine: 'GitHub Copilot CLI',
        engineId: 'copilot',
        engineVersion: '1.0.83',
        requestedModel: 'gpt-5.4',
        resolvedModel: 'gpt-5.4',
        firewallVersion: 'v0.28.15'
      })
    ]);
    expect(batch.runs[0]).not.toHaveProperty('number');
    expect(batch.audits.map((event) => event.type)).toEqual(expect.arrayContaining([
      'workflow_run_started',
      'workflow_run_completed',
      'workflow_run_usage',
      'workflow_run_assessment',
      'agent.session',
      'audit.finding',
      'audit.missing_tool',
      'github_api_rate_limit'
    ]));
    expect(batch.audits).toEqual(expect.arrayContaining([
      expect.objectContaining({
        type: 'audit.finding',
        code: 'high_token_usage',
        summary: 'Slow response'
      }),
      expect.objectContaining({
        type: 'firewall.steering',
        code: 'token_steering',
        status: 'token_steering',
        timestamp: '2026-09-09T04:00:35.000Z',
        summary: '[AWF TOKEN WARNING] 90% of the AI credit budget is used.'
      }),
      expect.objectContaining({
        type: 'firewall.steering',
        code: 'timeout_steering',
        status: 'timeout_steering',
        summary: '[AWF TIME WARNING] 2 minutes remain before the workflow times out.'
      })
    ]));
    expect(batch.tools).toEqual(expect.arrayContaining([
      expect.objectContaining({
        source: 'mcp',
        type: 'mcp.tool_call',
        correlationId: 'call-7',
        summary: 'github/get_file',
        requestBytes: 42,
        responseBytes: 128
      }),
      expect.objectContaining({
        source: 'mcp',
        type: 'tool.execution_complete',
        correlationId: 'call-7',
        status: 'success'
      }),
    ]));
    expect(batch.skills).toEqual([
      expect.objectContaining({
        type: 'skill.invoked',
        name: 'review',
        invocationCount: 3,
        failedCount: 1,
        activationSource: 'usage_summary'
      })
    ]);
    expect(batch.friction).toEqual([
      expect.objectContaining({
        type: 'workflow_run_friction',
        measurementState: 'statistical',
        canonicalUnit: 'aic',
        countedOccurrences: 2,
        aic: 0.25,
        totalTokens: 15,
        frictionRatio: 0.1
      })
    ]);
    expect(batch.issues).toEqual(expect.arrayContaining([
      expect.objectContaining({
        source: 'safe-output',
        type: 'safe_output.result',
        safeOutputType: 'create_pull_request',
        githubEntityType: 'pull_request',
        correlationId: 'https://github.com/githubnext/gh-cao/pull/43',
        runId: 'github:run:githubnext/gh-cao:303',
        payloadRef: 'gh-aw-logs-shards#L4',
        isPullRequest: true
      })
    ]));
    expect(batch.audits).toEqual(expect.arrayContaining([
      expect.objectContaining({
        source: 'safe-output',
        type: 'safe_output.result',
        safeOutputType: 'create_issue',
        correlationId: 'draft-issue'
      }),
      expect.objectContaining({
        source: 'safe-output',
        type: 'safe_output.result',
        safeOutputType: 'report_incomplete',
        summary: 'Required vulnerability-alert evidence was unavailable.'
      })
    ]));
    expect(batch.domains).toEqual(expect.arrayContaining([
      expect.objectContaining({
        source: 'firewall',
        type: 'firewall.http_access',
        domain: 'api.github.com',
        decision: 'allowed',
        requestCount: 3
      }),
      expect.objectContaining({
        source: 'firewall',
        type: 'firewall.http_access',
        domain: 'api.github.com',
        decision: 'denied',
        requestCount: 1
      })
    ]));
  });

  it('names the failed job when native collection retains only the job listing', () => {
    const content = JSON.stringify({
      schema_version: 5,
      kind: 'run',
      run: {
        run_id: 405,
        run_attempt: 1,
        organization: 'githubnext',
        repository: 'githubnext/gh-cao',
        workflow_name: 'Simulated',
        workflow_path: '.github/workflows/simulated.md',
        status: 'completed',
        conclusion: 'failure',
        created_at: '2026-09-09T04:00:00Z',
        updated_at: '2026-09-09T04:01:00Z',
        job_details: [{ id: 91, name: 'agent', conclusion: 'failure' }]
      }
    });

    const batch = normalize(adaptCachedGhAwJsonl(content, {
      context: JSON.parse(readFileSync(join(fixtureRoot, 'context.json'), 'utf8'))
    }).observations);

    expect(batch.runs).toEqual([expect.objectContaining({
      failureJob: 'agent',
      failureDetail: 'Job agent concluded failure'
    })]);
    expect(batch.runs[0].failureMessage).toBeUndefined();
  });

  it('prefers explicit failure metadata over a mismatched failed job listing', () => {
    const adapt = (/** @type {Record<string, unknown>} */ failure) => {
      const content = JSON.stringify({
        schema_version: 5,
        kind: 'run',
        run: {
          run_id: 406,
          run_attempt: 1,
          organization: 'githubnext',
          repository: 'githubnext/gh-cao',
          workflow_name: 'Simulated',
          workflow_path: '.github/workflows/simulated.md',
          status: 'completed',
          conclusion: 'failure',
          created_at: '2026-09-09T04:00:00Z',
          updated_at: '2026-09-09T04:01:00Z',
          job_details: [{ id: 92, name: 'listed-job', conclusion: 'failure' }],
          ...failure
        }
      });

      return normalize(adaptCachedGhAwJsonl(content, {
        context: JSON.parse(readFileSync(join(fixtureRoot, 'context.json'), 'utf8'))
      }).observations).runs[0];
    };

    expect(adapt({ failure_job: 'explicit-job' })).toMatchObject({
      failureJob: 'explicit-job'
    });
    expect(adapt({ failure_job: 'explicit-job' }).failureDetail).toBeUndefined();
    expect(adapt({
      failure_job: 'explicit-job',
      failure_message: 'Explicit failure message'
    })).toMatchObject({
      failureJob: 'explicit-job',
      failureMessage: 'Explicit failure message',
      failureDetail: 'Explicit failure message'
    });
  });

  it('retains failed job diagnostics and runtime metadata for driver exits', () => {
    const content = JSON.stringify({
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 404,
        run_attempt: 1,
        organization: 'githubnext',
        repository: 'githubnext/gh-cao',
        workflow_name: 'Optimization / Token Optimizer',
        workflow_path: '.github/workflows/optimization-token-optimizer.md',
        status: 'completed',
        conclusion: 'failure',
        failure_kind: 'driver_exit',
        failure_detail: 'Agent process exited with code 1.',
        failure_log: '##[error]Agent process exited with code 1.',
        created_at: '2026-09-09T04:00:00Z',
        updated_at: '2026-09-09T04:01:00Z',
        job_details: [{
          name: 'agent',
          conclusion: 'failure',
          steps: [{ name: 'Execute agent', conclusion: 'failure' }]
        }],
        aw_info: {
          engine_id: 'copilot',
          engine_name: 'GitHub Copilot CLI',
          model: 'gpt-5.4',
          agent_version: '1.0.87',
          cli_version: 'v0.89.21'
        }
      }
    });

    const batch = normalize(adaptCachedGhAwJsonl(content, {
      context: JSON.parse(readFileSync(join(fixtureRoot, 'context.json'), 'utf8'))
    }).observations);

    expect(batch.runs).toEqual([expect.objectContaining({
      failureKind: 'driver_exit',
      failureJob: 'agent',
      failureMessage: 'Agent process exited with code 1.',
      failureStep: 'Execute agent',
      failureLog: '##[error]Agent process exited with code 1.',
      ghAwVersion: 'v0.89.21',
      engine: 'GitHub Copilot CLI',
      engineVersion: '1.0.87',
      requestedModel: 'gpt-5.4',
      resolvedModel: 'gpt-5.4'
    })]);
  });

  it('resolves pathless raw runs from declared workflow name hints', () => {
    const content = JSON.stringify({
      schema_version: 2,
      kind: 'workflow_runs',
      request: { repository: 'githubnext/gh-cao' },
      payload: [{
        databaseId: 303,
        attempt: 1,
        workflowName: 'Dashboard',
        displayTitle: 'Build dashboard',
        agent_id: ' ',
        model_id: '',
        status: 'completed',
        conclusion: 'success',
        createdAt: '2026-09-09T03:59:00Z',
        updatedAt: '2026-09-09T04:01:00Z'
      }]
    });

    const batch = normalize(adaptCachedGhAwJsonl(content, {
      workflowHints: [{
        owner: 'githubnext',
        repository: 'gh-cao',
        name: 'Dashboard',
        path: '.github/workflows/dashboard.md'
      }]
    }).observations);

    expect(batch.workflows).toEqual([
      expect.objectContaining({
        id: 'workflow:githubnext%2Fgh-cao%3A.github%2Fworkflows%2Fdashboard.md',
        path: '.github/workflows/dashboard.md'
      })
    ]);
    expect(batch.runs).toEqual([
      expect.objectContaining({
        workflowId: batch.workflows[0].id,
        workflowPath: '.github/workflows/dashboard.md',
        agentId: 'copilot',
        modelId: 'auto'
      })
    ]);
  });

  it('does not infer targets outside the workflow dispatch run-name contract', () => {
    const content = JSON.stringify({
      schema_version: 2,
      kind: 'workflow_runs',
      request: { repository: 'githubnext/gh-cao' },
      payload: [
        {
          databaseId: 304,
          attempt: 1,
          workflowName: 'Dashboard',
          displayTitle: 'Dashboard worker · github/gh-aw · review',
          event: 'push',
          status: 'completed',
          conclusion: 'success',
          createdAt: '2026-09-09T03:59:00Z',
          updatedAt: '2026-09-09T04:01:00Z'
        },
        {
          databaseId: 305,
          attempt: 1,
          workflowName: 'Dashboard',
          displayTitle: 'Build dashboard',
          event: 'workflow_dispatch',
          status: 'completed',
          conclusion: 'success',
          createdAt: '2026-09-09T03:59:00Z',
          updatedAt: '2026-09-09T04:01:00Z'
        }
      ]
    });

    const batch = normalize(adaptCachedGhAwJsonl(content, {
      workflowHints: [{
        owner: 'githubnext',
        repository: 'gh-cao',
        name: 'Dashboard',
        path: '.github/workflows/dashboard.md'
      }]
    }).observations);

    expect(batch.runs).toHaveLength(2);
    expect(batch.runs.every((run) => run.targetRepository === undefined)).toBe(true);
  });

  it.each([4, 5])('maps schema-v%s and mixed-version shards like schema-v2 across input paths', async (version) => {
    const original = readFileSync(join(fixtureRoot, 'cached-v2.jsonl'), 'utf8');
    const expected = adaptCachedGhAwJsonl(original);
    for (const mixed of [false, true]) {
      const content = original.trim().split('\n').map((line, index) => {
        const envelope = JSON.parse(line);
        envelope.schema_version = mixed && index % 2 === 0 ? 2 : version;
        if (envelope.schema_version === 4 && envelope.kind === 'run') {
          envelope.run.dispatch_coordinator = { operations: [] };
        }
        return JSON.stringify(envelope);
      }).join('\n') + '\n';
      for (const input of [content, new TextEncoder().encode(content)]) {
        expect(adaptCachedGhAwJsonl(input)).toEqual(expected);
      }
      const bytes = new TextEncoder().encode(content);
      async function* chunks() {
        for (let start = 0; start < bytes.length; start += 37) {
          yield bytes.subarray(start, start + 37);
        }
      }
      const { payloadIdentity, ...streamed } = await adaptCachedGhAwJsonlStream(chunks());
      expect(payloadIdentity).toMatch(/^[a-f0-9]{64}$/);
      expect(streamed).toEqual(expected);
      expect(relationshipErrors(normalize(streamed.observations))).toEqual([]);
    }
  });

  it.each([1, 3, 6, '4', null])('rejects unsupported cached JSONL schema version %s', async (version) => {
    const content = JSON.stringify({ schema_version: version, kind: 'run', run: {} }) + '\n';
    for (const input of [content, new TextEncoder().encode(content)]) {
      expect(() => adaptCachedGhAwJsonl(input)).toThrow('Unsupported gh-aw JSONL schema version at line 1');
    }
    async function* chunks() { yield content; }
    await expect(adaptCachedGhAwJsonlStream(chunks())).rejects.toThrow('Unsupported gh-aw JSONL schema version at line 1');
  });

  it('retains lifecycle observations with their append-only optimizer run context', () => {
    const run = {
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 1186001,
        run_attempt: 1,
        organization: 'githubnext',
        repository: 'githubnext/gh-cao',
        workflow_name: 'Optimization / Token Optimizer',
        workflow_path: '.github/workflows/optimization-token-optimizer.md',
        status: 'completed',
        conclusion: 'success',
        created_at: '2026-09-15T04:00:00Z',
        updated_at: '2026-09-15T04:02:00Z'
      }
    };
    const lifecycle = {
      schema_version: 2,
      kind: 'token_efficiency_lifecycle_observation',
      observation: {
        schemaVersion: 1,
        lifecycleObservationId: 'token-lifecycle:retained',
        observedAt: '2026-10-17T00:00:00Z',
        controlRepository: 'githubnext/gh-cao',
        claimRunId: '1189002',
        claimRunAttempt: 1,
        actor: 'maintainer',
        optimizerRunId: '1186001',
        optimizerRunAttempt: 1,
        optimizerWorkflowPath: '.github/workflows/optimization-token-optimizer.md',
        optimizerWorkflowName: 'Optimization / Token Optimizer',
        targetRepo: 'octo/example',
        workflowPath: '.github/workflows/review.md',
        opportunityId: 'token-opportunity:retained',
        interventionId: 'token-intervention:retained',
        previousInterventionState: 'accepted',
        interventionState: 'running',
        previousRecommendationDisposition: 'unapplied',
        recommendationDisposition: 'applied',
        evidenceState: 'complete',
        safeOutputId: 'github:issue:githubnext/gh-cao:11861',
        safeOutputUrl: 'https://github.com/githubnext/gh-cao/issues/11861',
        sourceProvenance: {
          kind: 'workflow-dispatch-claim',
          sourceId: 'github-actions-run:githubnext/gh-cao:1189002:attempt:1'
        }
      }
    };

    const content = `${JSON.stringify(run)}\n${JSON.stringify(lifecycle)}\n`;
    const batch = normalize(adaptCachedGhAwJsonl(content).observations);
    expect(relationshipErrors(batch)).toEqual([]);
    expect(batch.runs).toEqual([
      expect.objectContaining({ githubRunId: '1186001', attempt: 1 })
    ]);
    expect(batch.audits.find((event) =>
      event.lifecycleObservationId === 'token-lifecycle:retained'
    )).toMatchObject({
      interventionState: 'running',
      recommendationDisposition: 'applied'
    });
  });

  it('ignores unsupported cached JSONL kinds in string and binary input', () => {
    const content = [
      '{"schema_version":2,"kind":"unknown","value":"ignored"}',
      '{"schema_version":2,"kind":"github_api_rate_limit","rate_limit":{"host":"github.com"}}'
    ].join('\n');

    for (const input of [content, new TextEncoder().encode(content)]) {
      expect(adaptCachedGhAwJsonl(input)).toMatchObject({
        records: 1,
        rateLimits: 1
      });
    }
  });

  it('keeps unsupported eval evidence as Audit without inventing a comparable Eval', () => {
    const content = `${JSON.stringify({
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 607, run_attempt: 1,
        organization: 'githubnext', repository: 'gh-cao',
        workflow_name: 'Worker', workflow_path: '.github/workflows/worker.md',
        created_at: '2026-09-17T00:00:00Z',
        evals: [{ id: 'unverified', answer: 'MAYBE' }],
        graders: { results: [{ status: 'unavailable', value: 'not-a-number' }] },
        experiments: { assignments: { prompt: null }, counts: { prompt: 10 } }
      }
    })}\n`;
    const batch = normalize(adaptCachedGhAwJsonl(content).observations);
    expect(batch.experiments).toEqual([]);
    expect(batch.experimentAssignments).toEqual([]);
    expect(batch.graders).toEqual([]);
    expect(batch.graderObservations).toEqual([]);
    expect(batch.evals).toEqual([]);
    expect(batch.evalObservations).toEqual([]);
    expect(batch.audits.map((record) => record.type)).toContain('workflow_run_eval_unclassified');
    expect(batch.audits.map((record) => record.type)).toContain('grader.result');
    expect(relationshipErrors(batch)).toEqual([]);
  });

  it('normalizes only explicitly shaped eval answers tied to the producing run', () => {
    const content = `${JSON.stringify({
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 608, run_attempt: 1,
        organization: 'githubnext', repository: 'gh-cao',
        workflow_name: 'Worker', workflow_path: '.github/workflows/worker.md',
        created_at: '2026-09-17T00:00:00Z',
        evals: [
          { id: 'correctness', answer: 'YES', runId: '608', timestamp: '2026-09-17T00:01:00Z' },
          { id: 'uncertain', answer: 'UNKNOWN' },
          { id: 'mismatch', answer: 'NO', runId: '999' },
          { id: 'bad-timestamp', answer: 'YES', timestamp: 'not-a-date' },
          { id: 'conflicting-run-alias', answer: 'YES', runId: '608', runid: '999' },
          { id: 'wrong-attempt', answer: 'NO', run_attempt: 2 },
          { id: { untrusted: 'id' }, answer: 'YES' },
          { id: 'invalid-run', answer: 'YES', runId: null }
        ]
      }
    })}\n`;
    const batch = normalize(adaptCachedGhAwJsonl(content).observations);
    expect(batch.evals?.map((record) => record.name)).toEqual(['correctness', 'uncertain']);
    expect(batch.evalObservations?.map((record) => [record.evalResult, record.status])).toEqual([
      ['YES', 'pass'], ['UNKNOWN', 'unavailable']
    ]);
    expect(batch.evalObservations?.every((record) => record.runId === batch.runs[0].id)).toBe(true);
    expect(batch.audits.filter((record) => record.type === 'eval.result')).toHaveLength(2);
    expect(batch.evalObservations?.every((record) =>
      batch.audits.some((audit) => audit.id === record.auditId && audit.runId === record.runId)
    )).toBe(true);
    expect(batch.audits.filter((record) => record.type === 'workflow_run_eval_unclassified')).toHaveLength(6);
    expect(relationshipErrors(batch)).toEqual([]);
  });

  it('links grader and eval experiments only to explicit own assignments with matching variants', () => {
    const results = [
      { id: 'matching', experimentId: 'prompt', variant: 'candidate' },
      { id: 'mismatch', experimentId: 'prompt', variant: 'control' },
      { id: 'missing', experimentId: 'absent' },
      { id: 'invalid', experimentId: 'invalid' },
      { id: 'prototype', experimentId: 'toString' }
    ];
    const batch = normalize(adaptCachedGhAwJsonl(`${JSON.stringify({
      schema_version: 5, kind: 'run', run: {
        run_id: 608, run_attempt: 1, organization: 'octo', repository: 'octo/api',
        workflow_name: 'Worker', workflow_path: '.github/workflows/worker.lock.yml',
        created_at: '2026-10-15T10:00:00Z',
        experiments: { assignments: { prompt: 'candidate', invalid: true } },
        graders: { results: results.map((row) => ({ ...row, value: 0.5, status: 'pass' })) },
        evals: results.map((row) => ({ ...row, answer: 'YES' }))
      }
    })}\n`).observations);
    expect(batch.experiments).toHaveLength(1);
    for (const records of [batch.graderObservations, batch.evalObservations]) {
      expect(records?.filter((row) => row.experimentId)).toEqual([
        expect.objectContaining({ experimentId: batch.experiments?.[0].id, variant: 'candidate' })
      ]);
    }
    expect(relationshipErrors(batch)).toEqual([]);
  });

  it('precomputes immutable run aggregates and gives every detail record a run identity', () => {
    const content = `${JSON.stringify({
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 303,
        run_attempt: 1,
        organization: 'githubnext',
        repository: 'gh-cao',
        workflow_name: 'Activity',
        workflow_path: '.github/workflows/cao-activity.yml',
        status: 'completed',
        created_at: '2026-09-17T00:00:00Z',
        started_at: '2026-09-17T00:00:01Z',
        updated_at: '2026-09-17T00:00:11Z',
        completed_at: '2026-09-17T00:00:06Z',
        agent_id: 'copilot',
        model_id: 'gpt-5.4',
        experiments: { assignments: { prompt: 'candidate' }, counts: { prompt: 100 } },
        graders: { results: [{
          id: 'operational-value', value: 0.8,
          experimentId: 'prompt', variant: 'candidate',
          timestamp: '2026-09-17T00:00:09Z', evaluatorDigest: 'evaluator:v1',
          metrics: [{ id: 'accepted-outcomes', value: 8 }]
        }] },
        audit: {
          firewall_analysis: { requests_by_domain: { 'api.github.com:443': { allowed: 4, blocked: 2 } } },
          mcp_tool_usage: { tool_calls: [{ output_size: 128 }, { output_size: 64 }] },
          key_findings: [{ severity: 'high' }],
          recommendations: [{ priority: 'medium' }]
        }
      }
    })}\n`;
    const batch = normalize(adaptCachedGhAwJsonl(content).observations);

    expect(batch.runs[0]).toMatchObject({
      agentId: 'copilot',
      modelId: 'gpt-5.4',
      agenticDurationSeconds: 5,
      firewallAllowedCalls: 4,
      firewallBlockedCalls: 2,
      mcpToolCalls: 2,
      mcpResponseBytes: 192,
      operationalGrader: 8,
      highPriorityAuditItems: 1,
      mediumPriorityAuditItems: 1
    });
    const records = [...batch.domains, ...batch.tools, ...batch.audits, ...batch.issues];
    expect(records.length).toBeGreaterThan(0);
    expect(records.every((record) => record.runId === batch.runs[0].id)).toBe(true);
    expect(relationshipErrors(batch)).toEqual([]);
    expect(batch.experiments).toHaveLength(1);
    expect(batch.experimentAssignments).toEqual([
      expect.objectContaining({ experimentId: batch.experiments?.[0].id, variant: 'candidate', runId: batch.runs[0].id })
    ]);
    expect(batch.graders).toHaveLength(1);
    expect(batch.graderObservations).toEqual([
      expect.objectContaining({
        graderId: batch.graders?.[0].id,
        experimentId: batch.experiments?.[0].id, variant: 'candidate',
        evaluatorDigest: 'evaluator:v1', timestamp: '2026-09-17T00:00:09.000Z',
        metrics: [{ id: 'accepted-outcomes', value: 8 }],
        value: 0.8, runId: batch.runs[0].id
      })
    ]);
    expect(batch.audits.some((record) => record.id === batch.graderObservations?.[0].auditId)).toBe(true);
    expect(batch.evals).toEqual([]);
    expect(batch.evalObservations).toEqual([]);
  });

  it('keeps null aggregate evidence unavailable', () => {
    const batch = normalize(adaptCachedGhAwJsonl(`${JSON.stringify({
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 304,
        run_attempt: 1,
        organization: 'githubnext',
        repository: 'gh-cao',
        workflow_name: 'Activity',
        workflow_path: '.github/workflows/cao-activity.yml',
        status: 'completed',
        created_at: '2026-09-17T00:00:00Z',
        updated_at: '2026-09-17T00:00:01Z',
        firewall_analysis: null,
        mcp_tool_usage: null,
        audit: {
          firewall_analysis: { requests_by_domain: { 'api.github.com:443': { allowed: 4, blocked: 2 } } },
          mcp_tool_usage: { tool_calls: [{ output_size: 128 }] }
        }
      }
    })}\n`).observations);

    expect(batch.runs[0]).toMatchObject({
      firewallAllowedCalls: null,
      firewallBlockedCalls: null,
      mcpToolCalls: null,
      mcpResponseBytes: null
    });
  });

  it('treats observed empty top-level MCP evidence as zero', () => {
    const batch = normalize(adaptCachedGhAwJsonl(`${JSON.stringify({
      schema_version: 2,
      kind: 'run',
      run: {
        run_id: 305,
        run_attempt: 1,
        organization: 'githubnext',
        repository: 'gh-cao',
        workflow_name: 'Activity',
        workflow_path: '.github/workflows/cao-activity.yml',
        status: 'completed',
        created_at: '2026-09-17T00:00:00Z',
        updated_at: '2026-09-17T00:00:01Z',
        mcp_tool_usage: { tool_calls: [] },
        audit: { mcp_tool_usage: { tool_calls: [{ output_size: 128 }] } }
      }
    })}\n`).observations);

    expect(batch.runs[0]).toMatchObject({
      mcpToolCalls: 0,
      mcpResponseBytes: 0
    });
  });
});