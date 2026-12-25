import json,re,subprocess
from pathlib import Path
r=Path(__file__).resolve().parents[1];p=r/'api/openapi.yaml';x=json.loads(p.read_text());index=json.loads(subprocess.check_output(['go','run','./scripts/schema-index.go'],cwd=r));schemas=x['components']['schemas'];used={};building=set()
def name(key):
 tail=key.replace('internal/application/features/','').replace('internal/application/','').replace('internal/domain/','Domain/').replace('/admin','');return 'Admin'+''.join(v[:1].upper()+v[1:] for v in re.split(r'[/_.]',tail))
def typ(t,key):
 if t.startswith('*'):return {'anyOf':[typ(t[1:],key),{'type':'null'}]}
 if t.startswith('[]'):return {'type':'array','items':typ(t[2:],key)}
 if t.startswith('map['):return {'type':'object'}
 if t in ['string','s.Date','domain.Status','s.Status','s.ContentType','domain.Level','Level']:return {'type':'string'}
 if t in ['int','int64','uint64']:return {'type':'integer'}
 if t=='bool':return {'type':'boolean'}
 if t in ['s.ID']:return {'type':'string','pattern':'^[1-9][0-9]{0,9}$'}
 if t=='time.Time':return {'type':'string','format':'date-time'}
 if '.' in t:
  alias,ts=t.split('.',1);imports=index[key]['imports'];path=imports.get(alias,'').replace('github.com/Nikoo-Asadnejad/portfolio/backend/','');target=path+'.'+ts
 else:target=index[key]['package']+'.'+t
 if target not in index:return {'type':'string'}
 return build(target)
def properties(key):
 out={};req=[]
 for f in index[key]['fields']:
  tag=f['tag'];t=f['type']
  if tag=='-':continue
  if not f['names']:
   target=index[key]['package']+'.'+t
   if target in index:
    props,required=properties(target);out.update(props);req+=required
   continue
  for n in f['names']:
   prop=(tag.split(',')[0] if tag else n) or n;out[prop]=typ(t,key)
   if 'omitempty' not in tag:req.append(prop)
 return out,req
def build(key):
 n=name(key)
 if n not in used:
  used[n]=key;props,required=properties(key);schemas[n]={'type':'object','additionalProperties':False,'properties':props}
  # DTO inputs are validated by domain rules; list mandatory fields for public command contracts.
  suffix=key.rsplit('.',1)[1]
  if suffix not in ['Fields','Input','CreateCommand','LoginCommand','PasswordCommand','RoleSelection','PermissionSelection','ResetPasswordCommand'] and required:schemas[n]['required']=required
 return {'$ref':'#/components/schemas/'+n}
def dto(feature,t):return build('internal/application/features/'+feature+'.'+t)
def page(item):return {'type':'object','properties':{'items':{'type':'array','items':item},'page':{'type':'integer'},'limit':{'type':'integer'},'total':{'type':'integer'}},'required':['items','page','limit','total']}
def response(schema=None,description='Success',etag=False):
 out={'description':description}
 if schema:out['content']={'application/json':{'schema':schema}}
 if etag:out['headers']={'ETag':{'schema':{'type':'string'},'description':'Quoted expected aggregate version'}}
 return out
errs={'400':'BadRequest','401':'Unauthorized','403':'Forbidden','404':'NotFound','409':'Conflict','413':'PayloadTooLarge','415':'UnsupportedMediaType','428':'PreconditionRequired','429':'TooManyRequests','503':'ServiceUnavailable'}
for status,label in errs.items():x['components'].setdefault('responses',{})['Admin'+label]={'description':label,'content':{'application/json':{'schema':{'$ref':'#/components/schemas/Error'}}}}
parameters=[{'in':'query','name':'page','schema':{'type':'integer','minimum':1,'maximum':10000,'default':1}},{'in':'query','name':'limit','schema':{'type':'integer','minimum':1,'maximum':100,'default':20}}]
def op(method,path,label,body=None,result=None,status=200,version=False,auth=True,etag=False,description=None):
 operation={'operationId':label,'tags':['Admin'],'responses':{str(status):response(result,etag=etag)}}
 if description:operation['description']=description
 if auth:operation['security']=[{'AdminBearer':[]}]
 args=[]
 if '{id}' in path:args.append({'in':'path','name':'id','required':True,'schema':{'type':'string','pattern':'^[1-9][0-9]{0,9}$'}})
 if version:args.append({'in':'header','name':'If-Match','required':True,'schema':{'type':'string','pattern':'^"[1-9][0-9]*"$'},'description':'Owning Resume version for child writes; root version for independent root writes'})
 if args:operation['parameters']=args
 if body:operation['requestBody']={'required':True,'content':{'application/json':{'schema':body}}}
 for status,labelerr in errs.items():operation['responses'][status]={'$ref':'#/components/responses/Admin'+labelerr}
 x['paths'].setdefault(path,{})[method]=operation
roots=[('projects','project/admin'),('articles','article/admin'),('cheat-sheets','cheatsheet/admin'),('skills','skill/admin'),('profile','profile/admin'),('resume','resume/admin'),('inquiries','inquiry/admin'),('contacts','contact'),('links','link'),('users','user'),('roles','role')]
for path,feature in roots:
 single=path in ['profile','resume'];base='/api/v1/admin/'+path;item=dto(feature,'Item');fields=dto(feature,'Fields');create=dto(feature,'CreateCommand') if path in ['users','roles'] else fields
 op('post',base,'createAdmin'+path.title().replace('-',''),create,item,201,etag=True)
 op('get',base,'getCurrent'+path.title() if single else 'listAdmin'+path.title().replace('-',''),result=item if single else page(item),etag=single)
 if not single:x['paths'][base]['get']['parameters']=parameters
 detail=base if single else base+'/{id}'
 if not single:op('get',detail,'getAdmin'+path.title().replace('-',''),result=item,etag=True)
 patch={'type':'object','additionalProperties':False,'properties':schemas[fields['$ref'].split('/')[-1]]['properties'],'minProperties':1}
 op('patch',detail,'patchAdmin'+path.title().replace('-',''),patch,item,version=True,etag=True)
 op('delete',detail,'deleteAdmin'+path.title().replace('-',''),status=204,version=True)
 if not single:op('put',detail,'replaceAdmin'+path.title().replace('-',''),fields,item,version=True,etag=True)
 if path in ['projects','articles','cheat-sheets']:
  for action in ['publish','unpublish','archive']:op('post',detail+'/'+action,action+path.title().replace('-',''),result=item,version=True,etag=True)
  op('put',base+'/order','reorderAdmin'+path.title().replace('-',''),{'type':'array','items':build('internal/application/command.OrderChange')},status=204)
x['paths']['/api/v1/admin/skills']['get']['parameters']=parameters+[{'in':'query','name':'q','schema':{'type':'string'},'description':'Literal case-insensitive partial match; prefix matches precede name/ID ordering'}]
for section,feature in [('experiences','experience'),('education','education'),('languages','language'),('courses','course'),('skills/groups','group')]:
 feature='resume/'+feature;base='/api/v1/admin/resume/'+section;fields=dto(feature,'Fields');result=dto(feature,'Result');listing=dto(feature,'ListResult')
 op('get',base,'listResume'+section.title().replace('/',''),result=listing,etag=True)
 op('post',base,'createResume'+section.title().replace('/',''),fields,result,201,version=True,etag=True)
 detail=base+'/{id}';op('get',detail,'getResume'+section.title().replace('/',''),result=result,etag=True)
 op('put',detail,'replaceResume'+section.title().replace('/',''),fields,result,version=True,etag=True)
 patch={'type':'object','properties':schemas[fields['$ref'].split('/')[-1]]['properties'],'additionalProperties':False,'minProperties':1}
 op('patch',detail,'patchResume'+section.title().replace('/',''),patch,result,version=True,etag=True)
 op('delete',detail,'deleteResume'+section.title().replace('/',''),status=204,version=True,etag=True)
 op('put',base+'/order','reorderResume'+section.title().replace('/',''),{'type':'array','items':{'type':'string','pattern':'^[1-9][0-9]{0,9}$'}},{'type':'object','properties':{'version':{'type':'integer'}}},version=True,etag=True)
for section in ['summary','projects','skills','cv']:
 base='/api/v1/admin/resume/'+section;feature='resume/sections/'+section
 op('get',base,'getResumeSection'+section.title(),result=dto(feature,'Result'),etag=True)
 op('put',base,'replaceResumeSection'+section.title(),dto(feature,'Input'),{'type':'object','properties':{'version':{'type':'integer'}}},version=True,etag=True)
op('delete','/api/v1/admin/resume/cv','clearResumeCv',status=204,version=True,etag=True)
for section in ['image','highlight-skills']:
 base='/api/v1/admin/profile/'+section
 op('get',base,'getProfile'+section.title().replace('-',''),result=dto('profile','ImageFields') if section=='image' else {'type':'array','items':{'type':'string','pattern':'^[1-9][0-9]{0,9}$'}},etag=True)
 op('put',base,'setProfile'+section.title().replace('-',''),dto('profile','ImageFields') if section=='image' else {'type':'array','items':{'type':'string','pattern':'^[1-9][0-9]{0,9}$'}},{'type':'object','properties':{'version':{'type':'integer'}}},version=True,etag=True)
op('delete','/api/v1/admin/profile/image','clearProfileImage',status=204,version=True,etag=True)
for section in ['contacts','skills','links']:
 base='/api/v1/admin/resume/'+section
 op('patch',base,'patchResumeReferences'+section.title(),dto('resume','Patch'+section.title()+'Command'),{'type':'object','properties':{'version':{'type':'integer'}}},version=True,etag=True)
op('get','/api/v1/admin/resume/references','getResumeReferences',result=dto('resume','References'),etag=True)
op('get','/api/v1/admin/profile/links','getProfileLinkReferences',result=dto('profile','LinkReferences'),etag=True)
op('patch','/api/v1/admin/profile/links','patchProfileLinkReferences',dto('profile','PatchLinksCommand'),{'type':'object','properties':{'version':{'type':'integer'}}},version=True,etag=True)
op('put','/api/v1/admin/users/{id}/roles','assignUserRoles',dto('user','RoleSelection'),dto('user','Item'),version=True,etag=True)
op('put','/api/v1/admin/users/{id}/password','resetUserPassword',dto('user','ResetPasswordCommand'),dto('user','Item'),version=True,etag=True)
op('put','/api/v1/admin/roles/{id}/permissions','setRolePermissions',dto('role','PermissionSelection'),dto('role','Item'),version=True,etag=True)
op('get','/api/v1/admin/permissions','getPermissionCatalog',result={'type':'array','items':{'type':'string'}})
op('get','/api/v1/admin/auth/me','getCurrentAccount',result=dto('auth','Me'))
op('put','/api/v1/admin/auth/password','changeOwnPassword',dto('auth','PasswordCommand'),status=204)
op('post','/api/v1/admin/auth/logout-all','logoutAllSessions',status=204)
op('get','/api/v1/admin/auth/csrf','bootstrapCsrf',result={'type':'object','properties':{'csrfToken':{'type':'string'}}},auth=False)
op('post','/api/v1/admin/auth/login','login',dto('auth','LoginCommand'),dto('auth','LoginResult'),auth=False,description='Requires allowed Origin and X-CSRF-Token from the host-only CSRF cookie. Sets HttpOnly refresh cookie and returns RS256 access JWT. Current account credentials must exist; no public signup.')
op('post','/api/v1/admin/auth/refresh','refreshAccess',result=dto('auth','LoginResult'),auth=False,description='Cookie-authenticated rotation. Requires CSRF proof and allowed Origin. Reusing a consumed refresh token revokes the family.')
op('post','/api/v1/admin/auth/logout','logout',status=204,auth=False,description='Cookie-authenticated and CSRF-protected; clears the refresh cookie and revokes the session even after access expiry.')
x['components']['securitySchemes']['AdminBearer']['description']='RS256 access JWT with PostgreSQL-backed session, account and role checks.'
x['components']['securitySchemes']['RefreshCookie']={'type':'apiKey','in':'cookie','name':'portfolio_refresh'}
for path in ['login','refresh','logout']:
 item=x['paths']['/api/v1/admin/auth/'+path]['post'];item.setdefault('parameters',[]).extend([{'in':'header','name':'Origin','required':True,'schema':{'type':'string'}},{'in':'header','name':'X-CSRF-Token','required':True,'schema':{'type':'string'}}])
 if path!='login':item['security']=[{'RefreshCookie':[]}]
op('post','/api/v1/admin/assets','uploadAsset',result=dto('assets','Receipt'),status=201,description='Raw PNG, JPEG or PDF bytes, maximum 5 MiB. Configure external storage directory/public URL before use.')
x['paths']['/api/v1/admin/assets']['post']['requestBody']={'required':True,'content':{typ:{'schema':{'type':'string','format':'binary'}} for typ in ['image/png','image/jpeg','application/pdf']}}
op('get','/api/v1/admin/publishing/jobs','getPublishingJobs',result={'type':'array','items':build('internal/infrastructure/persistence/postgres.PublishingJob')},description='Triggered confirms webhook acceptance, not completion of the external website build.')
# Additive public article discovery fields; existing contracts otherwise retained.
for key in ['contentLanguage','contentModifiedAt']:schemas['Article']['properties'][key]={'type':'string','format':'date-time'} if key.endswith('At') else {'type':'string'}
# TypeScript generator input: only exposed DTOs, no password hashes/session secrets.
for n in used:
 for prop in schemas[n].get('properties',{}):assert prop not in ['PasswordHash','passwordHash','RefreshSecret','refreshSecret'],(n,prop)
ids=[]
for path,operations in x['paths'].items():
 for method,o in operations.items():ids.append(o['operationId'])
assert len(ids)==len(set(ids)),'duplicate operation IDs'
def check(o):
 if isinstance(o,dict):
  if o.get('format')=='uuid':
   o.pop('format');o['pattern']='^[1-9][0-9]{0,9}$'
  if '$ref' in o:
   node=x
   for part in o['$ref'][2:].split('/'):node=node[part]
  for v in o.values():check(v)
 elif isinstance(o,list):
  for v in o:check(v)
check(x)
p.write_text(json.dumps(x,indent=2)+'\n');print(f'OpenAPI: {len(ids)} operations validated; {len(used)} code-derived DTO schemas')
