<?php
namespace Mixedguards;
use function PHPStan\dumpType;
class O { public ?int $n = null; /** @var array<string, mixed> */ public array $p = []; }
class C {
  /** @param array<mixed> $e */
  function a(array $e, mixed $m, mixed $n, object $o, ?O $on, O|string $os, mixed $q, mixed $r): void {
    $easy = $e['easy'];
    if (!empty($easy->options['delay'])) { dumpType($easy); dumpType($easy->options); echo $easy->options['delay'] / 1000; }
    if (isset($m->b)) { dumpType($m); dumpType($m->b); echo $m->c; }
    if (isset($n->b->c)) { dumpType($n); dumpType($n->b); dumpType($n->b->c); $n->foo(); }
    if (isset($o->b)) { dumpType($o->b); }
    if (isset($on->n)) { dumpType($on); }
    if (isset($os->n)) { dumpType($os); }
    if (!empty($q->b)) { dumpType($q); dumpType($q->b); }
    if (isset($r['x']->b)) { dumpType($r); dumpType($r['x']); dumpType($r['x']->b); }
    if (($m->z ?? null) !== null) { dumpType($m); }
  }
}
function size(): int {
  $option = \defined('CURLOPT_INFILESIZE_LARGE') ? (int) \constant('CURLOPT_INFILESIZE_LARGE') : \CURLOPT_INFILESIZE;
  dumpType(\constant('CURLOPT_INFILESIZE_LARGE'));
  dumpType(\constant('E_ALL'));
  dumpType(\constant('NOPE_X'));
  if (\defined('NOPE_X')) { dumpType(\constant('NOPE_X')); dumpType(\NOPE_X); }
  if (\defined('CURLOPT_INFILESIZE_LARGE')) { dumpType(\constant('CURLOPT_INFILESIZE_LARGE')); dumpType(\CURLOPT_INFILESIZE_LARGE); }
  return $option;
}
