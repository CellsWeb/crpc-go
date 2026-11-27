from pathlib import Path
import json,re,html,subprocess,collections
root=Path(__file__).resolve().parents[2] if Path(__file__).parent.name=='tools' else None
if root is None:raise SystemExit('Copy this script to docs/tools/render-reference.py before running')
node=(root/'packages').exists();rt='node' if node else 'go';p=root/'docs/reference/api-inventory.json';data=json.loads(p.read_text());commit=data['sourceCommit'];rows=data['entries'];docs=root/'docs'
supp=json.loads((root/'docs/tools/supplement.json').read_text())
for item in supp['entries']:
 if not any(r['id']==item['id'] for r in rows):rows.append(item)
data['exclusions']=supp.get('exclusions',[])
for r in rows:
 if not r['signature']:r['signature']='*Engine (inferred)' if r['identifier']=='DefaultEngine' else ('untyped string constant' if str(r['default']).startswith(chr(34)) else 'untyped integer constant')
def escape(s):return html.escape(str(s)).replace('|','&#124;').replace('[','&#91;').replace(']','&#93;').replace('\n',' ')
def slug(s):return re.sub(r'[^a-z0-9_-]+','-',s.lower()).strip('-')
# Applied runtime defaults are explicit, reviewable overrides to declaration defaults.
defaults={
 'CoreRpcOptions.functionsDir':'src/functions','CoreRpcOptions.middlewaresDir':'src/middlewares','CoreRpcOptions.port':'API_PORT or4000','CoreRpcOptions.host':'API_HOST or0.0.0.0','CoreRpcOptions.docs':'true outside production; production exact API_DOCS_ENABLED=true','CoreRpcOptions.rpcEndpoint':'API_RPC_ENDPOINT or/rpc','CoreRpcOptions.docsEndpoint':'API_DOCS_ENDPOINT or/docs','CoreRpcOptions.healthEndpoint':'API_HEALTH_ENDPOINT or/health','CoreRpcOptions.strict':'NODE_ENV=production','CoreRpcOptions.trustProxy':'false','CoreRpcOptions.trustedProxies':'[]','CoreRpcOptions.useHttpStatusCodes':'false','CoreRpcOptions.cors':'true','CoreRpcOptions.onTelemetry':'Declared but dropped by CoreRPC constructor in 2.0.0',
 'RpcClientConfig.rpcEndpoint':'/rpc','RpcClientConfig.timeoutMs':'30000ms','RpcClientConfig.fetchFn':'global fetch','RawRpcRequestOptions.rpcEndpoint':'/rpc','RawRpcRequestOptions.multipart':'false','RawRpcRequestOptions.timeoutMs':'30000ms','RawRpcRequestOptions.fetchFn':'global fetch','UseRpcQueryOptions.enabled':'true','RpcError.status':'200','RpcError.code':'internal_error',
 'CorsOptions.methods':'POST, GET, OPTIONS','CorsOptions.allowedHeaders':'Content-Type, Authorization, X-Request-Id, *','CorsOptions.exposedHeaders':'X-Request-Id','CorsOptions.credentials':'false','CorsOptions.maxAge':'86400 seconds','CorsOptions.origin':'wildcard when cors=true; otherwise explicit policy',
 'Config.RpcPath':'required nonempty leading-slash path','Config.CORS':'required non-nil policy','Config.Port':'<=0 →4000','Config.Host':'empty →0.0.0.0','Config.DocsEnabled':'false','Config.DocsPath':'/docs when docs enabled and path empty','Config.MaxRequestBodySize':'<=0 →10485760 bytes','Config.MaxMultipartFiles':'<=0 →20','Config.UseHttpStatusCodes':'false','Config.TelemetryHooks':'nil','Config.TrustProxy':'false','Config.TrustedProxies':'nil','Config.ReadTimeout':'<=0 →30s','Config.WriteTimeout':'<=0 →30s','Config.IdleTimeout':'<=0 →60s',
 'CorsConfig.AllowOrigins':'nil; explicit origin policy','CorsConfig.AllowMethods':'nil; see preflight implementation','CorsConfig.AllowHeaders':'nil','CorsConfig.AllowCredentials':'false','CorsConfig.MaxAge':'0 seconds','SchemaRule.Optional':'false','SchemaRule.Pattern':'not enforced by Validate; not emitted by ToJSONSchema','SchemaRule.Default':'nil; WithDefault stores metadata, does not apply values','FunctionMetadata.IsPublic':'false; ignored/deprecated','FunctionMetadata.isPublic':'undefined; ignored/deprecated','FunctionMetadata.worker':'undefined; discovery ignores metadata.worker; use module worker export',
}

coreEnv={
 'API_DOCS_ENABLED':('undefined; true outside production, production only exact "true"','Exact string "true" in production; CoreRPC.docs overrides'),
 'API_DOCS_ENDPOINT':('/docs','Path string; explicit CoreRPC.docsEndpoint overrides'),
 'API_HEALTH_ENDPOINT':('/health','Path string; explicit CoreRPC.healthEndpoint overrides'),
 'API_RPC_ENDPOINT':('/rpc','Path string; explicit CoreRPC.rpcEndpoint overrides'),
 'API_HOST':('0.0.0.0','Host string; explicit CoreRPC.host overrides'),
 'API_PORT':('4000','Number-converted string; explicit CoreRPC.port overrides'),
 'API_LOG_LEVEL':('silent in NODE_ENV=test or truthy VITEST; info otherwise','Pino level name'),
 'API_REQUEST_TIMEOUT_MS':('30000 ms','Finite number; <=0 disables; non-finite falls back to30000'),
 'API_WORKER_MAX_QUEUE_SIZE':('1000','Nonnegative safe integer; blank uses1000; invalid throws;0 no waiting'),
 'MAX_JSON_BODY_BYTES':('1048576','Finite nonnegative integer byte limit'),
 'MAX_MULTIPART_BYTES':('25000000','Decoded multipart byte budget; finite nonnegative integer'),
 'MAX_UPLOAD_FILE_BYTES':('10000000','Per-file byte budget; finite nonnegative integer'),
 'NODE_ENV':('undefined in raw core','production enables strict/default docs guard; test affects logger'),
 'RPC_FUNCTIONS_DIR':('undefined; scaffolder detects package/server, then src/functions','CLI/scaffolder directory; not a CoreRPC.functionsDir replacement'),
 'RPC_MIDDLEWARES_DIR':('undefined; scaffolder detects package/server, then src/middlewares','CLI/scaffolder directory; not a CoreRPC.middlewaresDir replacement'),
 'TS_NODE_DEV':('undefined','Truthy string signals source-TypeScript discovery mode'),
 'UPLOAD_TMP_DIR':('os.tmpdir()/cellsweb-uploads','Framework request-temporary path, not persisted UPLOAD_DIR'),
 'VITEST':('undefined','Truthy string: test logging/source discovery mode'),
}

# Snapshot baseline identifier mentions as a discovery signal, not semantic proof.
oldDocs={}
for file in subprocess.check_output(['git','ls-tree','-r','--name-only',commit,'docs'],cwd=root,text=True).splitlines():
 if file.endswith('.md'):oldDocs[file]=subprocess.check_output(['git','show',commit+':'+file],cwd=root,text=True)
for row in rows:
 name=row['identifier'];row['default']=defaults.get(name,row['default']);row['documentationBefore']=[file for file,body in oldDocs.items() if name in body][:5];row['missingOrIncorrectDocumentation']='No exact identifier mention in prior guides' if not row['documentationBefore'] else 'Prior identifier mentioned; generated reference and task guide now provide location; not a semantic-coverage claim'
 if name in ['CoreRpcOptions.onTelemetry','FunctionMetadata.worker','SchemaRule.Pattern','SchemaRule.Default']:row['missingOrIncorrectDocumentation']='Source behavior limitation explicitly documented; no runtime fix in this task'
 if row['package']=='core environment' and name in coreEnv:
  row['default']=coreEnv[name][0];row['allowedValues']=[coreEnv[name][1]];row['description']=coreEnv[name][1]
 if not node:
  row['required']=('Arguments required as shown; trailing variadic arguments may be omitted' if row['signature'].startswith('func ') else 'Exported field has Go zero value; Config.Validate and task guide define required fields' if row.get('symbol')=='field' else 'Export; see signature and configuration requirements')

 if row['package'].startswith('CLI ') and not row['package'].startswith('CLI prompt') and name.startswith('-'):
  f=row['source']['file'];flag=name
  if f.endswith('create.js'):
   if flag in ['--framework','-f']:row.update(allowedValues=['node','express','fastify','ultimate-express','hono','elysia','bun','1..7 plus aliases described in the CLI task guide'],default='node',required='optional')
   elif flag=='--pm':row.update(allowedValues=['npm','pnpm','yarn','bun'],default='pnpm',required='optional; supported package-manager names')
   elif flag in ['--name','-n']:row.update(allowedValues=['npm package-name string'],default='target directory basename',required='optional')
   else:row.update(allowedValues=['present (true)','omitted (false)'],default='false',required='optional flag')
  elif f.endswith(('create-function.js','create-middleware.js')):
   if flag in ['--ns','--namespace','--name','-n']:row.update(allowedValues=['valid registration identifier string; see CLI naming rules'],default='none',required='required in single-item mode; aliases and batch/file mode supported')
   elif flag=='--contentType':row.update(allowedValues=['json','multipart; any CLI value containing multipart normalizes to multipart'],default='json',required='optional')
   elif flag=='--middlewares':row.update(allowedValues=['comma-separated existing middleware names'],default='[]',required='optional')
   elif flag in ['--description','-d']:row.update(allowedValues=['description string'],default='undefined; generated fallback: Enforces security policies or request transformations for NAME',required='optional')
   elif flag in ['--batch','--file']:row.update(allowedValues=['JSON object/array specification' if flag=='--batch' else 'JSON specification file path'],default='undefined',required='optional alternative to single-item mode; file wins')
   else:row.update(allowedValues=['directory path'],default='detected project functions/middleware directory',required='optional')
  else:row.update(allowedValues=['external tool flag; see crpc command table'],default='command-specific',required='internal forwarding, not a CoreRpcOptions key')
 if row['package']=='Go CLI flag':
  flag=name.lstrip('-');row['allowedValues']=(['true','false']if flag=='multipart' else ['JSON array of FunctionSpec']if flag=='batch' else ['JSON specification file path']if flag=='file' else ['string'])
  row['required']='required in single-item mode'if flag in ['ns','name']else'optional'
 if not node:
  if name in ['Config.RpcPath','Config.CORS','MiddlewareAttachment.Name']:row['required']='required for this configuration/registration'
  if name in ['FunctionConfig.Namespace','FunctionConfig.FunctionName','FunctionDefinition.Namespace','FunctionDefinition.FunctionName']:row['required']='nonempty valid identifier for HTTP; key formatting itself is permissive'
  if name in ['FunctionConfig.Handler','FunctionDefinition.Handler']:row['required']='required for a callable function'
  if name in ['FunctionConfig.InputSchema','FunctionConfig.OutputSchema']:row.update(required='optional; inferred from struct type when omitted',default='schema.FromStruct of the generic type')
  if name=='FunctionConfig.ContentType':row.update(required='optional',default='application/json',allowedValues=['application/json','multipart/form-data'])
  if name in ['FunctionSpec.Namespace','FunctionSpec.FunctionName']:row.update(required='required nonempty CLI batch field',default='empty string; rejected if omitted')
  if name=='FunctionSpec.Multipart':row.update(required='optional',default='false',allowedValues=['true','false'])
  if name=='FunctionSpec.Middlewares':row.update(required='optional',default='nil (no attachments)',allowedValues=['array of middleware-name strings'])
  if name=='SchemaRule.Type':row['allowedValues']=['string','number','integer','boolean','array','object','file']
  if name=='FunctionDefinition.ContentType':row.update(default='empty; set explicitly for raw definitions',allowedValues=['application/json','multipart/form-data'])
 row['documentation']=row['documentation'].split('#')[0]+'#'+slug(row['id']);row['sourceSymbol']=row['identifier'];row['reviewedDefaultSource']='runtime configuration/schema guide for overrides; otherwise declaration/Go zero value'
 if node and row['id'].startswith('typebox:'):row['publicAccess']='Separate @sinclair/typebox dependency; not a rpc-core root export'
 if node and 'prompt:' in row['id']:row['documentation']='reference/cli.md#'+slug(row['id'])
 if node and row['package'].startswith('CLI '):row['documentation']='reference/cli.md#'+slug(row['id'])
 if not node and row['package'].startswith('cmd/'):row['publicAccess']='CLI implementation export, not recommended application SDK import; retained here for complete census';row['exampleTestReference']='cmd/crpc-go/commands/init_module_test.go'
 if row.get('exampleTestReference','').startswith('packages/rpc-client/src/react/'):row['exampleTestReference']='packages/rpc-client/src/react/query-lifecycle.test.ts'
by=collections.defaultdict(list)
for row in rows:by[row['documentation'].split('#')[0]].append(row)
for page,items in by.items():
 title={'reference/contracts.md':'Function module export inventory','reference/node-client.md':'Maintained Node IPC example client','reference/core.md':'Core runtime API','reference/client.md':'Client SDK API','reference/react.md':'React provider and hooks API','reference/schemas.md':'TypeBox schema option and constructor index','reference/rpc.md':'Go RPC API','reference/schema.md':'Native schema API','reference/nodebridge.md':'Node bridge API','reference/utilities.md':'Storage and image utilities API','reference/environment.md':'Environment key inventory','reference/cli.md':'CLI flag, prompt and scaffolding inventory'}[page]
 prologue='# '+title+'\n\nSource-generated identifiers, signatures and declaration defaults from the verified\nscaffolder-safety revision. Public API signatures remain compatible with v2.0.0.\nApplied constructor defaults are explicitly annotated; read the linked task guide\nbefore treating a declaration-only option as an active runtime feature.\n\n[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)\n\n'
 if 'schema' in page:prologue+='''Use JSON-compatible schemas for HTTP. TypeBox is imported from its own package,
not from rpc-core; native-only constructors do not create JSON serialization support.
Node's helper types File/Files/FormNum/FormBool appear in the core API reference.
Go Pattern/Default fields have the limitations described in the schema guide.
[Practical validation](../schemas.md) · [Multipart conversion](../coercion.md).

'''
 if page=='reference/cli.md':prologue+='The [CLI task guide](../cli.md) gives commands and validated values. Forwarded external compiler/test flags are not new framework APIs.\n\n'
 if page=='reference/utilities.md':prologue+='ModeS3 is a declared constant; this Go storage implementation writes local files. Image helpers persist files, not image resizing/codec transforms.\n\n'
 groups=collections.defaultdict(list)
 for row in items:groups[row['identifier'].split('.')[0]].append(row)
 out=prologue
 for group,groupRows in groups.items():
  out+='## '+escape(group)+'\n\n| Identifier / signature | Default / requirement | Behavior / source |\n|---|---|---|\n'
  for row in groupRows:
   src=row['source'];source=(f"https://github.com/CellsWeb/crpc-{rt}/blob/{commit}/{src['file']}#L{src['line']}" if not row.get('externalDependency') else 'https://www.npmjs.com/package/@sinclair/typebox/v/0.34.52')
   desc=row.get('description','').strip() or ('See type and linked source; application/native-only semantics are not inferred from a name.')
   out+=f"| <a id=\"{slug(row['id'])}\"></a><code>{escape(row['identifier'])}</code><br><code>{escape(row['signature'])}</code> | {escape(row['default'])}<br>{escape(row['required'])} | {escape(desc)} [source]({source}) |\n"
  out+='\n'
 dest=docs/page;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_text(out.rstrip()+chr(10))
p.write_text(json.dumps(data,indent=2)+'\n')
coverage={'sourceCommit':commit,'records':len(rows),'documented':len(rows),'justifiedExclusions':data.get('exclusions',[]),'missingReference':[],'baselineExactIdentifierMentions':sum(bool(r['documentationBefore']) for r in rows),'beforeMentionMethod':'Exact text search only; not a claim of semantic coverage','behaviorLimitations':[r['id'] for r in rows if r['identifier'] in ['CoreRpcOptions.onTelemetry','FunctionMetadata.worker','SchemaRule.Pattern','SchemaRule.Default']],'sourceAPIUnchanged':False,'publicSignaturesUnchangedFromV2':True,'scaffolderSafetyBehaviorChanged':True}
(docs/'reference/coverage.json').write_text(json.dumps(coverage,indent=2)+'\n');print(coverage['records'],'references rendered; all records have traceable anchors.')
