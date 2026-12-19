import importlib.util
from pathlib import Path
import tempfile
import unittest
spec=importlib.util.spec_from_file_location('scanner',Path(__file__).with_name('check-release.py'))
scanner=importlib.util.module_from_spec(spec);spec.loader.exec_module(scanner)
class ReleaseScanTest(unittest.TestCase):
 def test_private_files_and_redaction(self):
  with tempfile.TemporaryDirectory() as d:
   root=Path(d);(root/'auth.json').write_text('{}')
   secret='tvly-dev-'+'a'*40;(root/'payload').write_text(secret)
   errors=scanner.check(root)
   self.assertEqual(len(errors),2);self.assertNotIn(secret,str(errors))
 def test_known_secrets_and_symlinks(self):
  with tempfile.TemporaryDirectory() as d:
   root=Path(d);(root/'payload').write_text('synthetic-local-credential')
   (root/'link').symlink_to(root/'payload')
   self.assertEqual(len(scanner.check(root,[b'synthetic-local-credential'])),2)
 def test_clean(self):
  with tempfile.TemporaryDirectory() as d:
   root=Path(d);(root/'Info.plist').write_text('Faylum');self.assertEqual(scanner.check(root),[])
unittest.main()
