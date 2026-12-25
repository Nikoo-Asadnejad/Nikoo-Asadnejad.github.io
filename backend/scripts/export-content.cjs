// Run only from the backend. Reads the existing frontend sources, never modifies them.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const Module = require('node:module');
const frontend = path.resolve(__dirname, '../../frontend');
const ts = require(path.join(frontend, 'node_modules/typescript'));
function load(relative) {
  const filename = path.join(frontend, relative);
  const js = ts.transpileModule(fs.readFileSync(filename, 'utf8'), {compilerOptions:{module:ts.ModuleKind.CommonJS,esModuleInterop:true}}).outputText;
  const m = new Module(filename, module); m.filename=filename; m.paths=Module._nodeModulePaths(path.dirname(filename)); m._compile(js, filename); return m.exports;
}
const p=load('src/content/portfolio.ts'), a=load('src/content/articles.ts');
const cwd=process.cwd();process.chdir(frontend);const sheets=load('src/content/cheatSheets.ts').getCheatSheets();process.chdir(cwd);
// Keep seed identities stable across exports, separate from runtime sequence IDs.
const idMapPath=path.resolve(__dirname,'../seed/legacy-integer-ids.json');
const idMap=JSON.parse(fs.readFileSync(idMapPath,'utf8'));
let reservedID=Math.max(99,...Object.values(idMap))+1;
function id(key){
  const b=crypto.createHash('sha1').update('nikoo-portfolio:'+key).digest().subarray(0,16);
  b[6]=b[6]&15|80;b[8]=b[8]&63|128;
  const h=b.toString('hex');const legacy=[h.slice(0,8),h.slice(8,12),h.slice(12,16),h.slice(16,20),h.slice(20)].join('-');
  if(!Object.hasOwn(idMap,legacy)){
    if(reservedID>=1000)throw Error('Reserved seed identity range exhausted; allocate through a reviewed migration');
    idMap[legacy]=reservedID++;
  }
  return String(idMap[legacy]);
}

const root=(key)=>({ID:id(key),Version:1});
const catalog=new Map();
function skill(value,icon=''){const foundational=/\s*\(foundational\)$/i.test(value);const name=value.replace(/\s*\(foundational\)$/i,'');const key=name.trim().toLowerCase().replace(/\s+/g,' ');if(!catalog.has(key))catalog.set(key,{...root('skill:'+key),Name:name,IconKey:'',Level:null});const item=catalog.get(key);if(icon)item.IconKey=icon;if(foundational)item.Level='Foundational';return item.ID;}
const refs=values=>[...new Set(values.map(v=>skill(v)))];
let featured=0;
const projects=p.projects.map((x,i)=>({...root('project:'+x.slug),Slug:x.slug,Title:x.title,RepositoryURL:x.repositoryUrl,Description:x.description,SkillIDs:refs(x.technologies),FeaturedSkillIDs:refs(x.featuredTechnologies||[]),Type:x.featured?'Featured':'Normal',Status:'Published',DisplayOrder:i,FeaturedOrder:x.featured?featured++:null}));
function date(s){if(!s||s==='Present')return null;if(/^\d{4}$/.test(s))return s;let m=s.match(/^([A-Za-z]{3}) (\d{4})$/);if(m)return `${m[2]}-${String(['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'].indexOf(m[1])+1).padStart(2,'0')}`;m=s.match(/^([A-Za-z]{3}) (\d{1,2}), (\d{4})$/);if(m)return `${m[3]}-${String(['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'].indexOf(m[1])+1).padStart(2,'0')}-${m[2].padStart(2,'0')}`;throw Error('Unsupported source date: '+s);}
const period=s=>s.split(/\s+[–-]\s+/).map(date);
const slug=s=>s.toLowerCase().replace(/[^a-z0-9]+/g,'-').replace(/^-|-$/g,'');
featured=0;const articles=a.articles.map((x,i)=>({...root('article:'+x.url),Slug:slug(x.title),Title:x.title,Description:x.abstract,MediumURL:x.url,Body:'',Image:{},Metadata:{Tags:[]},Type:x.featured?'Featured':'Normal',Status:'Published',PublishedOn:date(x.published),DisplayOrder:i,FeaturedOrder:x.featured?featured++:null}));
const profile={...root('profile'),Name:p.profile.name,LocalizedName:p.profile.nameFa,Title:p.profile.title,Summary:p.profile.shortSummary,Email:p.profile.email,Phone:p.profile.phone,Location:p.profile.location,Image:{URL:p.profile.portrait,AltText:p.profile.name},HighlightSkillIDs:p.technologyHighlights.map(x=>skill(x.name,x.icon))};
const resume={...root('resume'),Summary:p.profile.summary,CVDocumentURL:p.profile.cv,CVPreviewURL:p.profile.cvPreview,ProjectIDs:p.projects.filter(x=>x.resumeOrder!==undefined).sort((a,b)=>a.resumeOrder-b.resumeOrder).map(x=>id('project:'+x.slug)),Experiences:p.experiences.map((x,i)=>{const [StartDate,EndDate]=period(x.period);return{ID:id('experience:'+x.company+':'+x.role+':'+StartDate),StartDate,EndDate,CompanyName:x.company,CompanyDescription:x.companySummary||'',CompanyLogoURL:x.companyLogo,CompanyURL:x.companyUrl||'',JobTitle:x.role,Achievements:x.achievements,DisplayOrder:i}}),Education:p.education.map((x,i)=>{const [StartDate,EndDate]=period(x.period);const [DegreeLevel,FieldOfStudy]=x.degree.split(' of ');return{ID:id('education:'+x.institution+':'+StartDate),StartDate,EndDate,InstitutionName:x.institution,FieldOfStudy,DegreeLevel,DisplayOrder:i}}),Courses:p.certifications.map((x,i)=>({ID:id('course:'+x.title+':'+x.provider),Title:x.title,ProviderName:x.provider,IssuedOn:date(x.issued),DurationHours:x.duration?parseInt(x.duration,10):null,Topics:x.topics,CredentialKind:x.title.includes('Conference')?'Attendance':'',CertificateImageURL:x.preview||'',CertificateDocumentURL:x.document||'',DisplayOrder:i})),Links:[['GitHub',p.profile.github,'github'],['LinkedIn',p.profile.linkedin,'linkedin'],['Medium',p.profile.medium,'medium']].map(([Title,URL,IconKey],i)=>({ID:id('link:'+Title),Title,URL,IconKey,DisplayOrder:i})),Languages:p.languages.map((x,i)=>({ID:id('language:'+x.name),Name:x.name,Proficiency:x.proficiency,DisplayOrder:i})),SkillGroups:p.skillGroups.map((x,i)=>({ID:id('skill-group:'+x.title),Name:x.title,SkillIDs:refs(x.skills),DisplayOrder:i}))};
const cheatSheets=sheets.map((x,i)=>({...root('cheat-sheet:'+x.slug),Slug:x.slug,Title:x.title,ShortTitle:x.shortTitle,Description:x.description,RepositoryURL:x.repositoryUrl,SourceCommit:x.sourceCommit,BodyMarkdown:fs.readFileSync(path.join(frontend,'src/content/cheat-sheets',x.slug+'.md'),'utf8'),Accent:x.accent,SkillIDs:refs([x.shortTitle]),DisplayOrder:i,Status:'Published'}));
const links=resume.Links.map(({DisplayOrder,...x})=>({...x,Version:1}));delete resume.Links;resume.LinkIDs=links.map(x=>x.ID);profile.LinkIDs=[...resume.LinkIDs];const contacts=[{...root('contact'),Email:profile.Email,Phone:profile.Phone,LinkIDs:[...resume.LinkIDs]}];delete profile.Email;delete profile.Phone;resume.ContactIDs=contacts.map(x=>x.ID);
const content={Links:links,Contacts:contacts,Profile:profile,Projects:projects,Articles:articles,Skills:[...catalog.values()],Resume:resume,CheatSheets:cheatSheets};
fs.writeFileSync(idMapPath,JSON.stringify(idMap,null,2)+'\n');
fs.writeFileSync(path.resolve(__dirname,'../seed/content.json'),JSON.stringify(content,null,2)+'\n');
