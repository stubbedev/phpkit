<?php
namespace Comparedoffsets;
use function PHPStan\dumpType;
function f1(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] > 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f2(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] >= 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f3(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] < 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f4(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] <= 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f5(mixed $m, mixed $n, int $i, string $s): void { if (1 < $m['a']) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f6(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] > $i) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f7(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] > $n) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f8(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] > $s) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f9(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] > 1.5) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f10(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] > 'x') { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f11(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] == 5) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f12(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] == $n) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f13(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] === $n) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f14(mixed $m, mixed $n, int $i, string $s): void { if (count($m['a']) > 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f15(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] <=> 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f16(mixed $m, mixed $n, int $i, string $s): void { if ($m['a'] + 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
function f17(mixed $m, mixed $n, int $i, string $s): void { if ($m[$s] > 1 && $m['a'] > 1) { dumpType($m['a']); echo $m['a']; } else { dumpType($m['a']); echo $m['a']; }
  echo $m['a']; }
