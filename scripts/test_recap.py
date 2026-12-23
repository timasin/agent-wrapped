import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / 'skills/agent-wrapped/scripts/recap.py'


class Recap(unittest.TestCase):
    def test_exports(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            gpt, claude = root / 'conversations-000.json', root / 'conversations.json'
            nodes = {}
            for key, parent, role in [('1', None, 'user'), ('2', '1', 'assistant'),
                                      ('3', '2', 'user'), ('4', '2', 'user')]:
                nodes[key] = dict(parent=parent, message=dict(
                    id=key, author=dict(role=role), create_time=1767223800,
                    content=dict(parts=['rewrite SECRET'])))
            gpt.write_text(json.dumps([dict(id='x', current_node='4', mapping=nodes)]))
            msgs = [dict(uuid=str(i), created_at=t, sender=sender, text='rewrite SECRET')
                    for i, (sender,t) in enumerate([
                        ('human','2026-03-04T10:00:00Z'),('assistant','2026-03-04T10:00:00Z'),
                        ('human','2024-01-01T10:00:00Z'),('human',None)])]
            claude.write_text(json.dumps([dict(uuid='x', chat_messages=msgs)]))
            out = root / 'cards.html'
            run = subprocess.run([sys.executable, SCRIPT, '--zone','Europe/Berlin',
                                  '--year','2026','--out',out,gpt,claude,gpt],
                                 check=True,capture_output=True,text=True)
            data = json.loads(run.stdout)
            self.assertEqual(data['time_persona'], 'Midnight Hacker')
            self.assertEqual(data['peak_label'], '12 AM')
            self.assertIn('Midnight Hacker', out.read_text())
            self.assertEqual(data['sources'], {'ChatGPT':2,'Claude':1})
            self.assertEqual([data[k] for k in ('days','chats','longest','skipped','persona')],
                             [2,2,2,1,'Wordsmith'])
            self.assertNotIn('SECRET',out.read_text()+run.stdout)
            self.assertNotIn('/*DATA*/',out.read_text())

    def test_clock(self):
        import runpy
        from zoneinfo import ZoneInfo
        mod = runpy.run_path(str(SCRIPT))
        rhythm = mod['rhythm']
        expected = (['Midnight Hacker']*5 + ['Early Bird']*4 + ['Morning Maestro']*3 +
                    ['Lunch Break Thinker']*2 + ['Afternoon Architect']*4 +
                    ['Evening Explorer']*4 + ['Midnight Hacker']*2)
        for h, name in enumerate(expected):
            self.assertEqual(rhythm({h: 2, (h+1)%24: 1})['time_persona'], name)
        self.assertEqual(rhythm({23: 3, 0: 3})['time_persona'], 'Midnight Hacker')
        self.assertEqual(rhythm({6: 3, 21: 3})['time_persona'], 'Split Shift')
        with tempfile.TemporaryDirectory() as folder:
            src = Path(folder) / 'conversations.json'
            src.write_text(json.dumps([dict(chat_messages=[
                dict(sender='human',created_at='2026-07-01T03:30:00Z'),
                dict(sender='assistant',created_at='2026-07-01T14:30:00Z')])]))
            data = mod['summarize']([src],2026,ZoneInfo('Europe/Berlin'))
            self.assertEqual((data['time_persona'],data['peak_hour']),('Early Bird',5))

    def test_timing_highlights(self):
        with tempfile.TemporaryDirectory() as folder:
            src = Path(folder) / 'highlights.json'
            src.write_text(json.dumps([['Theme','A','Story']] * 5))
            for args, name, source in [
                (['--hours','6','6','14'],'Early Bird','Sampled chats'),
                (['--usual-hour','0'],'Midnight Hacker','Self-reported'),
                (['--usual-period','evening'],'Evening Explorer','Self-reported')]:
                dst = Path(folder) / (name+'.html')
                run = subprocess.run([sys.executable,SCRIPT,'--highlights',src,'--out',dst,*args],
                                     check=True,capture_output=True,text=True)
                self.assertEqual(json.loads(run.stdout)['time_persona'],name)
                self.assertIn(source,dst.read_text())

    def test_highlights(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            src, dst = root / 'highlights.json', root / 'result.html'
            src.write_text(json.dumps([['Theme','A','</script><script>alert(1)']] * 3))
            subprocess.run([sys.executable,SCRIPT,'--highlights',src,'--out',dst],check=True)
            self.assertNotIn('</script><script>',dst.read_text())


if __name__ == '__main__':
    unittest.main()
