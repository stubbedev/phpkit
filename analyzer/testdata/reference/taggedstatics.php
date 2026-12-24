<?php
namespace TaggedStatics;
function f(string $k): void {
  /** @var array<string, int> $d */
  static $d = [];
  \PHPStan\dumpType($d);
  /** @var array<string, int> */
  static $e = [];
  \PHPStan\dumpType($e);
  /** @var array<string, int> */
  static $g = [], $h = [];
  \PHPStan\dumpType($g);
  \PHPStan\dumpType($h);
  /** @var int|null $i */
  static $i;
  \PHPStan\dumpType($i);
  $e['a'] = 1;
}
