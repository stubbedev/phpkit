<?php
namespace Rememberedflags;
use function PHPStan\dumpType;
class P {
  const KEEP = 2;
  const SKIP = 4;
  /** @var resource|null */ private $out = null;
  private function more(): bool { return (bool) rand(0, 1); }
  /** @return \Generator<string, string> */
  public function each(int $flags = 0): \Generator {
    $clear = !(self::KEEP & $flags);
    $yield = !(self::SKIP & $flags);
    while ($this->out !== null || ($yield && $this->more())) {
      if ($yield) {
        dumpType(self::SKIP & $flags);
        $o = (string) rand();
        if ($clear) { dumpType(self::KEEP & $flags); $o = ''; } else { dumpType(self::KEEP & $flags); }
        if ($o !== '') { yield 'out' => $o; }
      }
      if ($clear) { dumpType(self::KEEP & $flags); }
      if (!$clear) { dumpType(self::KEEP & $flags); }
      if (!$yield) { dumpType(self::SKIP & $flags); }
    }
    if ($clear) { dumpType(self::KEEP & $flags); }
  }
}
