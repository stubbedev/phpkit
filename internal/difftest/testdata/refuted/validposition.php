<?php

use Symfony\Component\Finder\Finder;

$root = sys_get_temp_dir().'/phpkit-'.bin2hex(random_bytes(4));
mkdir($root.'/kept/deeper', recursive: true);
mkdir($root.'/left');
mkdir($root.'/kept/dropped');
file_put_contents($root.'/kept/a.txt', 'needle');
file_put_contents($root.'/kept/b.txt', 'other');
file_put_contents($root.'/left/c.txt', 'needle');

$finder = Finder::create()->files()->in($root)->exclude(['left', 'kept/dropped', '/absent'])->ignoreVCSIgnored(true)
    ->filter(static fn (\SplFileInfo $file): bool => $file->getFilename() !== '', true)->name('*.txt')->path('kept')->contains('needle')
    ->size('< 1M')->date('since yesterday')->depth(['>= 1', '< 3']);
$found = array_map(static fn (\SplFileInfo $file): string => $file->getFilename(), iterator_to_array($finder, false));

$folders = array_map(static fn (\SplFileInfo $file): string => $file->getFilename(), iterator_to_array(Finder::create()->directories()->in($root)->depth(0)->sortByName(), false));

$null = false;
$probe = new class(new \ArrayIterator([1, 2]), $null) extends \FilterIterator {
    public function __construct(\Iterator $inner, private bool &$null)
    {
        parent::__construct($inner);
    }

    public function accept(): bool
    {
        $this->null = $this->null || null === $this->current();

        return true;
    }
};
$count = iterator_count($probe);

unlink($root.'/kept/a.txt');
unlink($root.'/kept/b.txt');
unlink($root.'/left/c.txt');
rmdir($root.'/kept/deeper');
rmdir($root.'/kept/dropped');
rmdir($root.'/kept');
rmdir($root.'/left');
rmdir($root);

return $found === ['a.txt'] && $folders === ['kept', 'left'] && $count === 2 && !$null;
