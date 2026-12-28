"""Run from WSL with Windows Chrome and a disposable PostgreSQL cluster."""
import os, shutil, subprocess as sp, tempfile, time
from pathlib import Path

here = Path(__file__).resolve().parent
backend = here.parents[2] / 'backend'
pg = Path(sp.check_output(['pg_config', '--bindir'], text=True).strip())
node = Path(os.getenv('WINDOWS_NODE', Path.home()/'.cache/task58/node_modules/node-win-x64/bin/node.exe'))
temp = sp.check_output(['cmd.exe','/c','echo %TEMP%'],cwd='/mnt/c',text=True).strip()
win = sp.check_output(['wslpath','-u',temp],text=True).strip()

def run(*args, **opts):
    sp.run(args, check=True, **opts)

with tempfile.TemporaryDirectory(dir='/tmp') as lab, tempfile.TemporaryDirectory(dir=win) as profile:
    d, client = Path(lab), Path(profile)
    shutil.copy(node, client/'node.exe')
    shutil.copy(here/'perf.mjs',client)
    for module in ['playwright-core','web-vitals']:
        shutil.copytree(here/'node_modules'/module,client/'node_modules'/module)
    if os.getenv('BASELINE') == '1':
        backend = shutil.copytree(backend,d/'backend',ignore=shutil.ignore_patterns('.env*'))
        run('git','apply','-R',here/'optimization.patch',cwd=d)
    run('go','build','-o',d/'api','./cmd/api',cwd=backend)
    run(pg/'initdb','-D',d/'db','-A','peer','--encoding=UTF8','--locale=C.UTF-8','--no-sync',stdout=sp.DEVNULL)
    ctl = [pg/'pg_ctl','-D',d/'db','-w']
    run(*ctl,'start','-l',d/'pg.log','-o',f"-k {lab} -h ''")
    proc = None
    try:
        dsn = f'host={lab} dbname=postgres'
        sql = ['psql','-Xq','-v','ON_ERROR_STOP=1',dsn]
        run(*sql,'-f',backend/'migrations/001_tasks.sql')
        run(*sql,'-c',"""INSERT INTO task.tasks
          (owner_id,title,description,status,priority,tags,created_at,updated_at)
          SELECT 'local-demo','Router '||n,'',CASE WHEN n%4=0 THEN 'done' ELSE 'todo' END,
          'medium','{}',now(),now() FROM generate_series(1,10000) n;
          ANALYZE task.tasks;""")
        proc = sp.Popen([d/'api'],env=dict(os.environ,DATABASE_URL=dsn,PORT='18058'),stdout=sp.DEVNULL)
        time.sleep(1.5)
        if proc.poll() is not None:
            raise RuntimeError('Temporary API failed to start')
        run('./node.exe','perf.mjs',cwd=client,timeout=120,
            env=dict(os.environ,WSLENV=os.getenv('WSLENV','')+':BASELINE'))
    finally:
        if proc:
            proc.terminate()
            proc.wait()
        run(*ctl,'stop')
