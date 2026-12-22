<?php
namespace Keycallbacks;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class P { public static function len(?string $s): int { return 1; } }
class C { /** @param array<string|bool|int> $ch */ public function __construct(private array $ch) {}
  /** @return array<string|bool|int> */
  public function gc(): array { return $this->ch; } }
class D extends P {
  public function mx(array $cs, C $q): void {
    echo max(array_map([__CLASS__, 'len'], array_keys($c = $q->gc()))) === 1;
    $k = array_keys($q->gc()); show($k);
    array_map([__CLASS__, 'len'], $k);
    array_map([D::class, 'len'], $k);
    array_map(self::len(...), $k);
    array_map('Keycallbacks\P::len', $k);
    array_map([$this, 'len'], $k);
    array_map([$this, 'ow'], $k);
    array_map([$this, 'ow'], array_keys($cs));
    array_map([__CLASS__, 'len'], array_keys($cs));
    foreach ($k as $kk) { self::len($kk); }
  }
  public function ow(string $x): int { return 1; }
}
class Z {
  /** @param callable(array-key): int $c */
  public function a($c): void {}
  /** @param callable((int|string)): int $c */
  public function b($c): void {}
  /** @param callable(__benevolent<int|string>): int $c */
  public function c($c): void {}
  /** @param callable(int|string): int $c
   * @param callable(string): int $s
   * @param callable(array-key): int $k */
  public function t($c, $s, $k): void {
    $this->a(fn (string $s): int => 1); $this->a('Keycallbacks\P::len'); $this->a($s); $this->a($c); $this->a($k);
    $this->b(fn (string $s): int => 1); $this->b($s);
    $this->c(fn (string $s): int => 1); $this->c($s);
  }
}
