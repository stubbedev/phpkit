<?php
namespace Membershipkinds;
use function PHPStan\dumpType;
function p(string $type): void {
  if ('b' === $type[1] && !$r = strrpos($type, 'x')) { return; }
  dumpType($type[1]);
  if ('b' !== $type[1]) { $r = 6; } else { dumpType($type[1]); dumpType($r); }
  echo $r;
}
/** @param array<string> $a */
function q(array $a, string $type): void {
  if ('b' === $a[1] && !$r = strrpos($type, 'x')) { return; }
  if ('b' !== $a[1]) { $r = 6; }
  echo $r;
}
