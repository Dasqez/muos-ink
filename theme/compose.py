"""Generate a separate SD-card merge tree. Source media are read-only."""
from build import *
import argparse,csv,sys

def compose(source,system,width,out,table=None,count=None,theme="Sage Ink"):
 source=Path(source).resolve(strict=True)
 out=Path(out).resolve()
 if out==source or source in out.parents or out in source.parents or out.exists():
  raise ValueError('Choose a new, separate output directory')
 if not source.is_dir() or not source.name:raise ValueError('Expected one system directory')
 media={}
 for kind in ['box','preview']:
  for file in sorted((source/kind).glob('*')):
   if file.is_file() and file.suffix.lower()=='.png':
    media.setdefault(file.stem,{})[kind]=file
 if table:
  with open(table,encoding='utf-8-sig',newline='') as f:
   for row in csv.DictReader(f):
    stem=row['filename'].strip()
    if not stem or stem in ['.','..','default'] or any(c in stem for c in '/\\:*?"<>|'):
     raise ValueError('Invalid filename stem')
    media.setdefault(stem,{}).update(title=row['title'],meta=row['metadata'])
 media.pop('default',None)
 if not media:raise ValueError('No matching files or CSV rows')
 cat=Path('MUOS/info/catalogue')
 dest=out/cat
 save(dest/(source.name+'.ini'),layout(width,'composed'))
 base=dest/source.name/'InkPanel'
 save(base/'default.png',panel(width,system,theme=theme,count=count))
 for stem,items in media.items():
  for kind in ['box','preview']:
   if kind in items:
    try:
     with Image.open(items[kind]) as im:im.load()
    except (OSError,Image.DecompressionBombError):
     print('Unreadable',items.pop(kind),file=sys.stderr)
  if 'box' not in items and not (source/'box'/(stem+'.png')).exists():
   save(out/'OptionalTriggers'/cat/source.name/'box'/(stem+'.png'),Image.new('RGBA',(2,2)))
  items.setdefault('title',stem)
  save(base/(stem+'.png'),panel(width,system,theme=theme,count=count,**items))
 print(len(media),'panels written to',base)
if __name__=='__main__':
 p=argparse.ArgumentParser(description=__doc__)
 p.add_argument('source',type=Path)
 p.add_argument('--system',required=True,choices=list(names))
 p.add_argument('--width',type=int,choices=list(WIDTHS),default=640)
 p.add_argument('--out',required=True,type=Path)
 p.add_argument('--table',type=Path)
 p.add_argument('--theme',choices=list(PALETTES),default='Sage Ink')
 p.add_argument('--count',type=int)
 compose(**vars(p.parse_args()))

