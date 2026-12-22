<?php
namespace Appendedkeys;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @template TKey of array-key
 * @template-covariant TValue */
class C {
  /** @var array<TKey, TValue> */
  protected $items = [];
  /** @param TValue ...$values */
  public function push(...$values): void { foreach ($values as $value) { $this->items[] = $value; } show($this->items); }
  /** @param TValue $v */
  public function add($v): void { $this->items[] = $v; show($this->items); }
  /** @param TValue ...$values */
  public function un(...$values): void { array_unshift($this->items, ...$values); show($this->items); }
  /** @param TKey|null $o
   * @param TValue $v */
  public function set($o, $v): void { if (is_null($o)) { $this->items[] = $v; } else { $this->items[$o] = $v; } }
  /** @param TKey|null $o
   * @param TValue $v */
  public function one(int $i, $v): void { $this->items[$i] = $v; }
  /** @param array<TKey, TValue> $a */
  public function p(array $a): void {}
  /** @param TValue $v */
  public function q(int $i, $v): void { $this->p([$i => $v]); $this->p([1 => $v]); }
}
class D {
  /** @var array<class-string, true> */
  private array $c = [];
  public function a(string $abs): void { unset($this->c[$abs]); show($this->c); }
  public function b(string $abs): void { if (isset($this->c[$abs])) { return; } $this->c[$abs] = true; show($this->c); }
  /** @param callable|array<string, int>|null $cb */
  public function fk($cb = null): void { $cb ??= function () { return 1; }; if (is_array($cb)) { show($cb); foreach ($cb as $u => $v) { show($u); $this->s($u); } } }
  public function s(string $u): void {}
  /** @param array<string, int> $x */
  public function k(array $x): void { show(array_keys($x)); $this->ps(...array_keys($x)); foreach ($x as $k => $_) { $this->s($k); } }
  public function ps(string ...$v): void {}
  private static bool $ia = false;
  /** @param object $b */
  public function o($b): void { show($b->options); if (isset($b->opt)) { show($b->opt); } echo $b->x ?: $b->y; }
  public function it(iterable $m, string|iterable $n): void { count($m); $n = is_iterable($n) ? $n : [$n]; show($n); count($n); foreach ($n as $kk => $vv) { if (count($n) > 1) {} } }
  /** @param mixed $h */
  public function h($h, $c): void { $f = function ($command) use ($h) { $m = method_exists($h, 'handle') ? 'handle' : '__invoke'; show($h); show($m); return $h->{$m}($command); }; $m = method_exists($h, 'handle') ? 'handle' : '__invoke'; show($h); }
  public function sl(): void { setlocale(\LC_CTYPE, 0); $x = setlocale(\LC_CTYPE, null); setlocale(\LC_CTYPE, $x); setlocale(LC_ALL, ['a', 'b']); setlocale(LC_ALL, 'a', 'b'); setlocale(LC_ALL, 'a', 1); setlocale(LC_ALL, '0'); setlocale(LC_ALL, 1.5); setlocale(LC_ALL, true); }
  public function rd(\Redis|\RedisCluster $r, string $k): bool { return $r->expire($k, 1); }
}
