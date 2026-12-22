<?php
namespace Agreed\Latedefinitions;
class Sess { public int $u = 0; public function &usage(): int { return $this->u; } }
abstract class Tag { abstract function t(): ?Tag; abstract function n(): string; }
class L1 extends Tag { function t(): ?Tag { return null; } function n(): string { return ''; } } class L2 { function t(): L1 { return new L1; } }
abstract class V {
  abstract function f(mixed $x): string;
  abstract function lk(): ?string;
  function fin(?Sess $s): int {
    if ($s instanceof Sess) { $a = $b = &$s->usage(); $b = 5; }
    try { $x = rand(); } finally { if ($s instanceof Sess) { $b = $a; } }
    return $x;
  }
  function fin2(?Sess $s): int {
    if ($s instanceof Sess) { $a = 5; }
    try { $x = rand(); } finally { if ($s instanceof Sess) { echo $a; } }
    return $x;
  }
  function orAssign(mixed $v): string {
    if (($v instanceof L1 && $tag = $v) || ($v instanceof L2 && $tag = $v->t())) {
      $s = $tag->n();
      if (null !== $tag->t()) { $s .= $tag->n(); }
      return $s;
    }
    return '';
  }
  /** @param array<int|string, string> $args */
  function lateDef(array $args, bool $b): string {
    $ps = null; $r = '';
    foreach ($args as $k => $v) {
      if (is_int($k)) { continue; }
      if (null === $ps) { $c = $this->f($k); $ps = [$k]; }
      if ($b) { foreach ($ps as $p) { $r .= $p; continue 2; } $r .= $c; }
      $r .= $c;
    }
    return $r;
  }
  function retry(bool $u): bool {
    if ($u) { try { $res = $this->f(1); $u = '' !== $res; } catch (\Throwable) { $u = false; } }
    if (!$u) { $res = $this->f(2); }
    return 'x' !== $res;
  }
  /** @param array<string, string> $st
   * @return array<string, string> */
  function keyAssign(array $st, string $p): array {
    $defs = [];
    foreach ($st as $k => $v) { $defs[$id = $p . $k] = $v; }
    foreach ($defs as $k => $d) { echo $id; }
    return $defs;
  }
  function logs(bool $d): void {
    $c = null;
    try { $c = $this->f(3); $this->f(4); } finally { if ($d) { echo null !== $c ? $c : ''; } }
  }
  /** @param array<mixed> $value */
  function exp(array $value): string {
    $line = ''; $size = 0; $code = '';
    foreach ($value as $k => $v) {
      $part = ''; $ps = 1;
      if (!is_int($k)) { $part .= $this->f($k); ++$ps; }
      if ('' !== $line && $size + $ps > 20) { $code .= $line; $line = $part; $size = $ps; }
      else { $line .= $part; $size += $ps; }
    }
    return $code . $line;
  }
  function attrs(\DOMElement $a): void { foreach ($a->attributes as $name => $n) { \Agreed\shown($name); \Agreed\shown($n); if (!\in_array($name, ['alias', 'id'], true)) { throw new \Exception($name); } } }
  /** @param resource $l */
  function lock(bool $q, $l): int {
    while (true) { try {
        if ($this->f(1) === '') { return 5; }
        if (!$q) { $l = null; return $this->lock(true, $this->g()); }
        if ($this->f(1) === 'x') continue;
      } finally { \Agreed\shown($l); if ($l) { flock($l, 1); } } }
  }
  /** @return resource */
  abstract function g();
  function ex(string $c): bool { if (!class_exists($c, false) && !interface_exists($c, false) && !trait_exists($c, false)) { return false; }
     return class_exists($c) || interface_exists($c); }
  function ex2(string $c): bool { if (class_exists($c, false) || interface_exists($c, false) || enum_exists($c)) { return false; } \Agreed\shown($c); return trait_exists($c); }
  /** @param array<string,mixed> $cfg */
  function as2(array $cfg, ?string $h, string $l): void {
    if (!is_array($fs = spl_autoload_functions())) { return; }
    if (!is_string($h ??= $l)) { return; }
    if (!isset($cfg['h'])) { $cfg['h'] = fn() => 1; } elseif (!is_callable($cfg['h'])) { return; }
    if (is_array($gs = spl_autoload_functions())) { echo 1; }
  }
}
class Nope { function __construct() { if (!class_exists('Missing\A') || !function_exists('nope_fn')) { throw new \Exception; } }
  function u(): void { new \Missing\A; \nope_fn(); $f = function () { new \Missing\A; }; $f(); }
  static function su(): void { new \Missing\A; }
}
if (class_exists(\Missing\B::class)) { $f = static function (int $n) { return \Missing\B::get($n); }; $f(1); }
