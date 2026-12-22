<?php
namespace Partialreads;
use function PHPStan\dumpType;
/** @return array<int>|false */ function af(): array|false { return []; }
class C {
  /** @param array<int>|false $f
   * @param array<int>|null $n
   * @param array<int>|string $s
   * @param array<int>|int $i
   * @param array<int>|\ArrayObject<int, int> $o */
  function u($f, $n, $s, $i, $o, string $k, array|false $w): void {
    unset($f[1]); dumpType($f); foreach ($f as $x) { echo $x; }
    unset($n[1]); dumpType($n);
    unset($s[1]); dumpType($s);
    unset($i[1]); dumpType($i);
    unset($o[1]); dumpType($o);
    $z = af(); unset($z[$k]); dumpType($z);
    if (af()) { foreach ([1] as $y) { unset($w[$y]); } } dumpType($w);
    foreach ($w as $x) { echo 1; }
  }
  function t(callable $c, ?callable $n, string $code): void {
    if (is_array($c)) { dumpType($c); dumpType($c[0]); dumpType($c[1]); echo $c[0]->foo; $c[0]->bar(); $h = $c[0]; echo $h->foo; $h->bar(); }
    if (!is_array($n)) { return; } dumpType($n); dumpType($n[0]);
    $h = $n[0]; echo $h->levels['a'];
  }
  function s(string $code): void {
    $code = preg_split('{x}m', $code, -1, \PREG_SPLIT_DELIM_CAPTURE); dumpType($code);
    if (1 === count($code)) { return; } dumpType($code);
    for ($i = 1; null !== $class = $code[$i] ?? null; $i += 2) { $m = $code[1 + $i]; dumpType($m); dumpType($code[1 + $i]); }
  }
  function i(mixed $use, string $class): void {
    $t = class_exists($use, false) ? 'class' : (interface_exists($use, false) ? 'interface' : 'trait');
    if (class_exists($class, false)) { echo 1; } elseif (interface_exists($class, false)) { echo 2; }
    if (is_string($use)) { $t = class_exists($use, false) ? 'class' : (interface_exists($use, false) ? 'interface' : 'trait'); }
    dumpType($use);
  }
  function p(string $type): void {
    foreach ([1, 2] as $_) {
      if ('\\' === $type[0] && !$p = strrpos($type, '\\', 1)) { continue; }
      if ('\\' !== $type[0]) { $p = 5; }
      dumpType($p);
    }
    if ('a' === $type && !$q = strrpos($type, 'x')) { return; }
    if ('a' !== $type) { $q = 6; }
    echo $q;
    if (isset($type[3]) || ('b' === $type[1] && !$r = strrpos($type, 'x'))) { return; }
    if ('b' !== $type[1]) { $r = 6; }
    echo $r;
  }
  function v(string $c, string $d): void { $x = openssl_encrypt('a', $c, 'k', 0, 'iv', $tag); dumpType($tag);
    openssl_encrypt('a', 'aes-256-gcm', 'k', 0, 'iv', $t2); dumpType($t2); openssl_encrypt('a', 'aes-256-cbc', 'k', 0, 'iv', $t3); dumpType($t3); openssl_encrypt('a', 'nope', 'k', 0, 'iv', $t4); dumpType($t4); }
}
