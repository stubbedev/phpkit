<?php
namespace Countedarrays;
use function PHPStan\dumpType;
/** @param list<string> $c
 * @param array<string, int> $m
 * @param array $u */
function a(array $c, array $m, array $u): void {
  if (\count($c) > 1) { dumpType($c); dumpType(count($c)); $c[] = 'a'; dumpType(count($c)); dumpType($c); } else { dumpType($c); dumpType(count($c)); }
  dumpType($c);
  if (\count($m) > 1) { dumpType($m); dumpType(count($m)); $m['x'] = 1; dumpType(count($m)); } else { dumpType($m); dumpType(count($m)); }
  if (\count($u) > 1) { dumpType($u); } else { dumpType($u); }
}
/** @param list<string> $c
 * @param array<string, int> $m */
function b(array $c, array $m): void {
  if (\count($c) >= 2) { dumpType($c); }
  if (\count($c) === 2) { dumpType($c); } else { dumpType($c); dumpType(count($c)); }
  if (\count($c) === 0) { dumpType($c); } else { dumpType($c); }
  if (\count($c) < 3) { dumpType($c); } else { dumpType($c); }
  if (\count($c)) { dumpType($c); dumpType(count($c)); } else { dumpType($c); dumpType(count($c)); }
  if (\count($m) === 2) { dumpType($m); } else { dumpType($m); }
  if (\count($m) < 3) { dumpType($m); } else { dumpType($m); }
  if (\count($c) > 1) { $c = array_unique($c); dumpType($c); }
  if (\count($c) > 1 && \count($c) > 1) { echo 1; }
}
/** @param list<string> $c */
function d(array $c): void {
  while (count($c) > 1) { array_pop($c); dumpType(count($c)); }
  dumpType(count($c));
  array_push($c, 'x');
  dumpType(count($c));
}
class P { /** @var list<int> */ public array $l = []; function f(): void { if (count($this->l) > 1) { dumpType(count($this->l)); $this->g(); dumpType(count($this->l)); $this->l[] = 1; dumpType(count($this->l)); } } function g(): void { $this->l = []; } }
