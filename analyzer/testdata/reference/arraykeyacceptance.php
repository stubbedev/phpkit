<?php
namespace Arraykeyacceptance;
/** @param array<string, mixed> $a */
function sm($a): void {}
/** @param array<string, int> $a */
function si($a): void {}
/** @param array<int, mixed> $a */
function im($a): void {}
/** @param array<class-string, mixed> $a */
function cm($a): void {}
/** @param array<array-key, mixed> $a */
function km($a): void {}
/** @param array<int|string, mixed> $a */
function um($a): void {}
/** @param iterable<string, mixed> $a */
function itm($a): void {}
/** @param \Traversable<string, mixed> $a */
function tm($a): void {}
/** @param list<mixed> $a */
function lm($a): void {}
/** @param array{a: mixed} $a */
function sh($a): void {}
/** @param callable(array<string, mixed>): void $a */
function ca($a): void {}
/** @param non-empty-array<string, mixed>|null $a */
function nn($a): void {}
/**
 * @param array<mixed> $am
 * @param array<int> $ai
 * @param array<array-key, mixed> $akm
 * @param array<int|string, mixed> $ism
 * @param array<mixed, mixed> $mm
 * @param \Traversable<mixed, mixed> $tr
 * @param iterable $it
 */
function t(array $a, $am, $ai, $akm, $ism, $mm, $tr, $it, mixed $x): void {
  sm($a); 
  sm($am);
  sm($akm);
  sm($ism);
  sm($mm);
  si($a);
  si($ai);
  im($a);
  im($am);
  cm($a);
  km($a);
  um($a);
  um($mm);
  itm($a);
  itm($it);
  tm($tr);
  lm($a);
  sh($a);
  nn($a);
  sm((array) $x);
  sm(array_merge($a, $a));
  sm(array_merge($am, []));
  if (is_array($x)) { sm($x); }
  ca(function (array $q): void {});
  foreach ($a as $k => $v) { sm([$k => $v]); }
  $z = []; foreach ($a as $k => $v) { $z[$k] = $v; } sm($z);
}
class P { /** @var array<string, mixed> */ private $p = []; 
 function a(array $a): void { $this->p = $a; }
 /** @return array<string, mixed> */ function b(array $a): array { return $a; }
}
/** @param array<string, int>|null $a */ function sn(?array $a): void {}
/** @param array<string, int>|string $a */ function ss($a): void {}
/** @param array<int> $b
 * @param array<int>|null $n */
function unions(array $b, ?array $n): void { sn($b); ss($b); sn($n); }
