"""Validate built paired sites and source-derived API inventory. Standard library only."""
from pathlib import Path
from html.parser import HTMLParser
from urllib.parse import urlsplit,unquote
import json,sys,re,hashlib
root=Path(sys.argv[1]).resolve();site=Path(sys.argv[2]).resolve();peer=Path(sys.argv[3]).resolve();rt='node' if (root/'packages').exists() else 'go'
class Page(HTMLParser):
 def __init__(self,p):
  super().__init__();self.anchors=set();self.links=[];self.feed(p.read_text())
 def handle_starttag(self,tag,attrs):
  a=dict(attrs)
  if 'id' in a:self.anchors.add(a['id'])
  if tag in ['a','img','script','link']:
   link=a.get('href') if tag in ['a','link'] else a.get('src')
   if link:self.links.append((tag,link))
cache={}
def page(p):
 if p not in cache:cache[p]=Page(p)
 return cache[p]
errors=[];checked=0;external=set();cross=0
for f in site.rglob('*.html'):
 for tag,link in page(f).links:
  u=urlsplit(link)
  if u.scheme in ['mailto','tel','data','javascript']:continue
  if u.netloc:
   match=re.match(r'^/crpc-(node|go)(/.*)?$',u.path)
   if u.netloc!='cellsweb.github.io' or not match:external.add(link);continue
   dest=(site if match[1]==rt else peer)/unquote((match[2] or '/').lstrip('/'));cross+=1
  elif u.path.startswith('/'):
   prefix='/crpc-'+rt+'/'
   dest=site/unquote(u.path[len(prefix):] if u.path.startswith(prefix) else u.path.lstrip('/'))
  else:dest=f.parent/unquote(u.path) if u.path else f
  if dest.is_dir():dest=dest/'index.html'
  checked+=1
  if not dest.exists():errors.append({'page':str(f.relative_to(site)),'link':link,'error':'missing target'});continue
  if u.fragment and dest.suffix=='.html' and unquote(u.fragment) not in page(dest).anchors:errors.append({'page':str(f.relative_to(site)),'link':link,'error':'missing anchor'})
data=json.loads((root/'docs/reference/api-inventory.json').read_text());ids=set();required=['id','identifier','source','signature','allowedValues','default','required','runtime','documentation','exampleTestReference'];badrefs=[]
for row in data['entries']:
 for k in required:
  if k not in row or row[k] is None:errors.append({'entry':row['id'],'error':'missing '+k})
 if row['id'] in ids:errors.append({'entry':row['id'],'error':'duplicate id'})
 ids.add(row['id'])
 doc,anchor=row['documentation'].split('#');htmlfile=site/doc.removesuffix('.md')/'index.html'
 if not htmlfile.exists() or anchor not in page(htmlfile).anchors:errors.append({'entry':row['id'],'error':'missing reference anchor'})
 src=row['source']['file']
 if not row.get('externalDependency') and not (root/src).exists():errors.append({'entry':row['id'],'error':'missing source '+src})
 test=row['exampleTestReference']
 if re.match(r'^(pkg|packages|docs|cmd|example-node)/',test) and not(root/test).exists():badrefs.append({'entry':row['id'],'reference':test})
result={'runtime':rt,'inventoryRecords':len(ids),'inventoryFieldsChecked':required,'htmlPages':len(list(site.rglob('*.html'))),'localLinkChecks':checked,'pairedSiteCrossLinks':cross,'externalLinksListedNotAllFetched':sorted(external),'errors':errors,'testReferenceErrors':badrefs,'pass':not errors and not badrefs}
print(json.dumps(result,indent=2));sys.exit(0 if result['pass'] else 1)
