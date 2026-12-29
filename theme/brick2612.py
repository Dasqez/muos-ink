"""Run after build.py and verify.py to package the Brick test for issue #2."""
from configparser import ConfigParser
from hashlib import sha256
from io import BytesIO
from zipfile import ZipFile, ZIP_DEFLATED
from PIL import Image, ImageChops
from build import DEST, ROOT, PALETTES, names, folder_names

RES = '1024x768'
PACK = ROOT.parent/'test-packs'/'Ink-3.3.1-test.2-Brick-2612.zip'

def add_tree(z, directory, prefix):
    for path in sorted(directory.rglob('*')):
        relative = path.relative_to(directory)
        if not path.is_file() or relative.parts[0] in ('640x480', '720x720', 'assets.muxzip'):
            continue
        if any(part.startswith('InkV3_') and part != 'InkV3_1024' for part in relative.parts):
            continue
        z.write(path, prefix + relative.as_posix())

def check(z, name):
    root = f'{name}/MUOS/theme/{name}/'
    catalogue = f'{name}/MUOS/info/catalogue/'
    assert z.read(root+'version.txt').strip() == b'2612'
    menu = root+RES+'/glyph/muxconfig/'
    assert {p[len(menu):] for p in z.namelist() if p.startswith(menu)} == {
        k+'.png' for k in 'general custom connect access power storage backup'.split()}
    def scheme(module):
        cfg = ConfigParser()
        cfg.read_string(z.read(root+RES+'/scheme/'+module+'.ini').decode())
        return cfg
    assert scheme('default').getint('status','PADDING_RIGHT') == 180
    collection = scheme('muxcollect')
    assert collection['misc'] == scheme('muxplore')['misc']
    assert collection.getint('glyph','LIST') == 33
    assert collection.getint('font','FONT_LIST_SIZE') == 20
    posters = catalogue+'Folder/InkV3_1024/'
    assert z.read(posters+'Nintendo Game and Watch.png') == z.read(posters+'Nintendo Game & Watch.png')
    assert catalogue+'Folder.ini' in z.namelist()
    for code, system in names.items():
        assert catalogue+system+'.ini' in z.namelist()
        assert catalogue+system+'/InkV3_1024/default.png' in z.namelist()
        data = z.read(posters+folder_names(code)[0]+'.png')
        im = Image.open(BytesIO(data)).convert('RGB')
        assert im.size == (1024,608)
        bounds = ImageChops.difference(im,Image.new('RGB',im.size,PALETTES[name])).getbbox()
        assert bounds and bounds[3] <= 464, (name,code,bounds)
        for alias in folder_names(code):
            assert z.read(posters+alias+'.png') == data
            trigger = z.read('FolderTriggers/MUOS/info/catalogue/Folder/box/'+alias+'.png')
            assert Image.open(BytesIO(trigger)).getbbox() is None

def package():
    with ZipFile(PACK,'w',ZIP_DEFLATED) as z:
        z.write(ROOT/'brick2612.txt','INSTALL.txt')
        for name in PALETTES:
            add_tree(z,DEST/'themes'/name,f'{name}/MUOS/theme/{name}/')
            add_tree(z,DEST/'assets'/name,f'{name}/MUOS/info/')
            add_tree(z,DEST/'Catalogue'/RES,name+'/')
        add_tree(z,DEST/'OptionalTriggers'/RES,'FolderTriggers/')
    with ZipFile(PACK) as z:
        assert z.testzip() is None
        assert len(set(p.casefold() for p in z.namelist())) == len(z.namelist())
        for name in PALETTES:
            check(z,name)
        print(len(z.namelist()),'files verified')
    sums = PACK.with_name('SHA256SUMS')
    lines = [line for line in sums.read_text().splitlines() if not line.endswith('  '+PACK.name)]
    lines.append(sha256(PACK.read_bytes()).hexdigest()+'  '+PACK.name)
    sums.write_text('\n'.join(lines)+'\n',encoding='ascii',newline='\n')
    print(lines[-1])

if __name__ == '__main__':
    package()
