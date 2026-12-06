// The private session lake (Blob + ADX) is modelled by the Aspire AppHost
// full-azure publish profile.
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const publish = await readFile(new URL('../../server/aspire/publish.go', import.meta.url), 'utf8');
const lake = publish.slice(publish.indexOf('func configureSessionLake('), publish.indexOf('// publishVault is'));

test('Only the full-azure profile adds the private session lake', () => {
  assert.match(publish, /if profile == profileFullAzure \{\s*configureSessionLake\(/);
  assert.match(publish, /profileFullAzure\s+= "full-azure"/);
});

test('Lake storage and ADX stay private with streaming ingestion', () => {
  assert.match(lake, /lakeSubnet\.AddPrivateEndpoint\(blobs\)/);
  assert.match(lake, /SetIsStreamingIngestEnabled\(true\)/);
  assert.match(lake, /KustoClusterPublicNetworkAccessDisabled/);
  assert.match(lake, /DatabaseName: ptr\(publishLakeDatabase\)/);
});

test('ADX is destination infrastructure, not an exporter or authority grant', () => {
  assert.doesNotMatch(lake, /RoleAssignments\(analytics|CAO_ADX_|CAO_SESSION_ARCHIVE|clientSecret|WithCreationScript/i);
  assert.match(lake, /AzureStorageRoleStorageBlobDataContributor/);
});
