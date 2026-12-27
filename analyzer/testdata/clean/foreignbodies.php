<?php
declare(strict_types=1);
namespace ForeignBodies;
function show(bool $b): void { echo $b ? "true\n" : "false\n"; }
final class Dying { public function __construct(public ?\Closure $f = null) {} public function __destruct() { if ($this->f) { ($this->f)(); } } public function __toString(): string { if ($this->f) { ($this->f)(); } return 'a'; } }
final class H { public ?Dying $b = null; public mixed $m = null; /** @var list<Dying> */ public array $l = []; public static ?Dying $s = null;
 public function clear(): void { $this->b = null; }
 public function clearMixed(): void { $this->m = null; }
 public function clearList(): void { $this->l = []; }
 public function clearItem(): void { unset($this->l[0]); }
 public function clearUnset(): void { unset($this->b); }
 public function clearPop(): void { array_pop($this->l); }
 public static function clearStatic(): void { self::$s = null; } }
function conv(mixed $v): string { return 'x' . $v; }
function convCall(mixed $v): string { return strval($v); }
function interp(mixed $v): string { return "$v"; }
function same(mixed $v): bool { return $v == 'q'; }
function inn(array $v): bool { return in_array('q', $v); }
function imp(array $v): string { return implode(',', $v); }
function srt(array $v): array { sort($v); return $v; }
function iter(iterable $v): int { $n = 0; foreach ($v as $x) { $n++; } return $n; }
function ech(mixed $v): void { echo $v; }
function prop(object $v): mixed { return $v->nope; }
function item(mixed $v): mixed { return $v['k']; }
function setp(object $v): void { $v->zip = 1; }
function cl(object $v): object { return clone $v; }
function js(mixed $v): string { return (string) json_encode($v); }
function cnt(\Countable $v): int { return count($v); }
function dyn(string $c): void { new $c; }
function made(\Closure $f): void { $x = new Dying($f); }
function cb(array $v, callable $f): array { return array_map($f, $v); }
function iss(object $v): bool { return isset($v->nope); }
function inst(H $h): void { $h->b = null; }
final class Magic implements \ArrayAccess, \Countable, \IteratorAggregate, \JsonSerializable { public function __construct(private \Closure $f) {} public function __get(string $n): mixed { ($this->f)(); return 1; } public function __set(string $n, mixed $v): void { ($this->f)(); } public function __isset(string $n): bool { ($this->f)(); return true; } public function __clone() { ($this->f)(); } public function offsetGet(mixed $o): mixed { ($this->f)(); return 1; } public function offsetSet(mixed $o, mixed $v): void {} public function offsetExists(mixed $o): bool { return true; } public function offsetUnset(mixed $o): void {} public function count(): int { ($this->f)(); return 1; } public function getIterator(): \Iterator { ($this->f)(); return new \ArrayIterator([1]); } public function jsonSerialize(): mixed { ($this->f)(); return 1; } }
function a(bool &$go, H $h): void { $go = true; $h->clear(); show($go === true); }
function b(bool &$go, H $h): void { $go = true; $h->clearMixed(); show($go === true); }
function c(bool &$go, H $h): void { $go = true; $h->clearList(); show($go === true); }
function d(bool &$go, H $h): void { $go = true; $h->clearItem(); show($go === true); }
function e(bool &$go, H $h): void { $go = true; $h->clearUnset(); show($go === true); }
function f(bool &$go, H $h): void { $go = true; $h->clearPop(); show($go === true); }
function g(bool &$go): void { $go = true; H::clearStatic(); show($go === true); }
function h(bool &$go, H $h): void { $go = true; inst($h); show($go === true); }
function i(bool &$go, Dying $d): void { $go = true; conv($d); show($go === true); }
function j(bool &$go, Dying $d): void { $go = true; convCall($d); show($go === true); }
function k(bool &$go, Dying $d): void { $go = true; interp($d); show($go === true); }
function l(bool &$go, Dying $d): void { $go = true; same($d); show($go === true); }
function m(bool &$go, Dying $d): void { $go = true; inn([$d]); show($go === true); }
function n(bool &$go, Dying $d): void { $go = true; imp([$d]); show($go === true); }
function o(bool &$go, Dying $d): void { $go = true; srt([$d, 'b']); show($go === true); }
function p(bool &$go, Magic $d): void { $go = true; iter($d); show($go === true); }
function q(bool &$go, Dying $d): void { $go = true; ech($d); show($go === true); }
function r(bool &$go, Magic $d): void { $go = true; prop($d); show($go === true); }
function s(bool &$go, Magic $d): void { $go = true; item($d); show($go === true); }
function t(bool &$go, Magic $d): void { $go = true; setp($d); show($go === true); }
function u(bool &$go, Magic $d): void { $go = true; cl($d); show($go === true); }
function v(bool &$go, Magic $d): void { $go = true; js($d); show($go === true); }
function w(bool &$go, Magic $d): void { $go = true; cnt($d); show($go === true); }
function x(bool &$go, \Closure $z): void { $go = true; made($z); show($go === true); }
function y(bool &$go, \Closure $z): void { $go = true; cb([1], $z); show($go === true); }
function z(bool &$go, Magic $d): void { $go = true; iss($d); show($go === true); }
/** @param array<int, ?Dying> $all */
function replace(array &$all): void { $all[0] = null; }
/** @param array<int, ?Dying> $all */
function through(array &$all): void { replace($all); }
function replaced(bool &$go, \Closure $z): void { $all = [new Dying($z)]; $go = true; replace($all); show($go === true); }
function replacedThrough(bool &$go, \Closure $z): void { $all = [new Dying($z)]; $go = true; through($all); show($go === true); }
$go = true; $x = function () use (&$go): void { $go = false; };
$full = function () use ($x): H { $h = new H; $h->b = new Dying($x); $h->m = new Dying($x); $h->l = [new Dying($x)]; return $h; };
$h1 = $full(); a($go, $h1); b($go, $h1); c($go, $h1); $h2 = $full(); d($go, $h2); e($go, $h2); $h3 = $full(); f($go, $h3); H::$s = new Dying($x); g($go); h($go, $h3);
$dd = new Dying($x); $mm = new Magic($x);
i($go, $dd); j($go, $dd); k($go, $dd); l($go, $dd); m($go, $dd); n($go, $dd); o($go, $dd); p($go, $mm); q($go, $dd); r($go, $mm); s($go, $mm); t($go, $mm); u($go, $mm); v($go, $mm); w($go, $mm); x($go, $x); y($go, $x); z($go, $mm);
replaced($go, $x); replacedThrough($go, $x);
$dd->f = null; $h1->m = null;
