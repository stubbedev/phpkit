<?php
namespace Agreed\Maybearguments;
function ks(string $s): void {}
function kd(\DOMNode $n): void {}
class A { public ?string $d; /** @var ?array<int|string,string> */ protected ?array $m = null; /** @var string|array<string> */ public $bcp;
 function q(string $x): string { return $x; }
 function ks(string $x): void {}
 /** @param string|array<string> $v */ function quote($v): string { if (is_array($v)) { return implode(',', array_map([$this, __FUNCTION__], $v)); } return $v; }
 /** @param string|array<string> $v */ function quote2($v): string { if (is_array($v)) { return implode(',', array_map([$this, 'q'], $v)); } return $v; }
 /** @return Coll<array-key, mixed> */ function c(mixed $a) { return (new Coll($a))->map(function ($v, $k) {  if (is_string($k) && is_string($v)) { return 1; } if (is_array($v)) { return 2; } if (is_null($v)) { $this->ks($k); return 3; } return 4; }); }

 function lab2(): ?string { return $this->m[count(array_keys($this->m))]; }
 function xx(\DOMNode $n, \DOMElement $e): void { foreach ($n->childNodes as $c) { \Agreed\shown([$c, $n->childNodes, $c->localName]); kd($c); if ('ph' === $c->localName) { continue; } kd($c); }
   foreach ($e->childNodes as $c) { if ($c instanceof \DOMText) { continue; }  kd($c); }  }
 function run2(): void { if (!method_exists($this, 'run')) { throw new \Exception; } $cb = fn () => $this->call([$this, 'run']); $cb2 = function () { $this->call([$this, 'run']); }; $this->call([$this, 'run']); }
 function call(callable|string $c): void {}
}
/** @template K of array-key
 * @template V */
class Coll { /** @param \Traversable<K, V>|iterable<K, V>|null $i */ function __construct($i = []) {}
 /** @template M
 * @param callable(V, K): M $c
 * @return static<K, M> */ function map(callable $c) { throw new \Exception; } }
/** @param array<string|\Stringable|false> $env */
function env(string $c, array $env): ?string { return preg_replace_callback('/"\$\{:([_a-zA-Z]++[_a-zA-Z0-9]*+)\}"/', function ($m) use ($env) { \Agreed\shown($m); if (!isset($env[$m[1]]) || false === $env[$m[1]]) { throw new \Exception; } \Agreed\shown($env[$m[1]]); return esc($env[$m[1]]); }, $c); }
function esc(?string $s): string { return ''; }

function doc(string $p): string { [$mt, $d] = explode(',', $p, 2) + [0 => '', 1 => null];  null !== $d || throw new \Exception; 
 return (string) $d; }
function rd(\SplFileObject $p, \finfo $f): string { $raw = $p->fread(5); \Agreed\shown($raw); false !== $raw || throw new \Exception; \Agreed\shown($raw); return (string) $f->buffer($raw); }
function sp(string $i): array { if (0 < $x = strpos($i, '::') ?: strpos($i, '->')) { \Agreed\shown($x); return [substr($i, 0, $x)]; } return []; }
function sp2(string $i): array { if (0 < $x = strpos($i, '::')) { \Agreed\shown($x); return [substr($i, 0, $x)]; } if (0 < ($x = strpos($i, 'q'))) { \Agreed\shown($x); } if (($x = strpos($i, 'z')) > 0) { \Agreed\shown($x); } return []; }
function rep(?string $c): string { return $c == '' ? '' : trim($c, '\\'); }
function rep2(?string $c, string $n): string { if ($c == '') { \Agreed\shown($c); return ''; } \Agreed\shown($c); if ($c != '') { \Agreed\shown($c); } if ($n == '0') {} else { \Agreed\shown($n); } return $c; }
function mb(string $s): void { $o = mb_internal_encoding();  mb_internal_encoding($o);  ks(ini_get('memory_limit')); }
class Bi { function cb(string $k): ?\Closure { return null; } function r(string $k): mixed { $b = $this; if ($b && $b->cb($k)) { return call_user_func($b->cb($k), 1); } return null; } }
/** @param array<string, string> $a
 * @param array<int|string, int> $w */ function shf(array $a, array $w): void { $r = array_shift($w); $rel = [['a:b' => 1]]; $x = array_shift($a); \Agreed\shown([key($a), key($w), $x]); explode(':', key($w)); }
/** @param array<int, string> $mp */ function spl(array $mp, string $before): void { $index = null; foreach ([$before] as $b) { $mi = array_search($b, $mp); \Agreed\shown($mi); if ($mi !== false && (is_null($index) || $mi > $index)) { $index = $mi + 1; } } if (is_null($index)) { return; } \Agreed\shown($index); array_splice($mp, $index, 0, ['x']); }

/** @param callable-string $c */ function cs(string $c): void {} const F = [1 => 'png', 2 => 'gif']; function im(int $t): void { cs('image' . F[$t]); cs('image' . [1 => 'png', 2 => 'gif'][$t]); cs('imagepng'); }
function li(\ReflectionClass $c): void { $in = []; $p = []; do { $in[] = class_implements($c->name); } while ($c = $c->getParentClass()); while ($in) {  $own = array_diff_key(array_pop($in), $p); $p += $own;  } }
class Ev { /** @var string[]|null */ public ?array $a = null; /** @param string|array<string>|null $v */ function z($v, bool $b, $w): bool { (is_string($v) && is_string($w)) || throw new \Exception; \Agreed\shown([$v, $w]); $r = $v; $q = $w; if ($b) { $r = $w; $q = $v; } \Agreed\shown([$r, $q]); return str_starts_with($r, $q); } }
