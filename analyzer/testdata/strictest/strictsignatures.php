<?php
namespace StrictRules;
/** @template T */
class Base {
  /** @param array<string, int> $a */
  public function one(array $a): void {}
  /** @param int|string $a */
  public function two($a): void {}
  /** @param callable(int): string $c */
  public function three(callable $c): void {}
  /** @param array<string, int> $a */
  public static function four(array $a): void {}
  /** @return array<string, int> */
  public function five(): array { return []; }
  /** @param list<int> $a */
  public function six(array $a): void {}
  /** @param T $a */
  public function seven($a): void {}
}
/** @extends Base<int> */
class Child extends Base {
  /** @param array<string, int<0, 5>> $a */
  public function one(array $a): void {}
  /** @param int $a */
  public function two($a): void {}
  /** @param callable(int|string): string $c */
  public function three(callable $c): void {}
  /** @param array<string, string> $a */
  public static function four(array $a): void {}
  /** @return array<string, int|string> */
  public function five(): array { return []; }
  /** @param array<int> $a */
  public function six(array $a): void {}
  /** @param string $a */
  public function seven($a): void {}
}
class Missing {
  /** @return mixed */
  public function a(int $i) { if ($i) { return 1; } }
  public function b(int $i): mixed { if ($i) { return 1; } }
  public function c(int $i) { if ($i) { return 1; } }
  /** @return mixed */
  public function d() { }
  /** @return mixed|null */
  public function e(int $i) { if ($i) { return 1; } }
}
class Loops {
  /** @param list<int> $l */
  public function a(array $l, int $n): void {
    for ($i = 0; $i < 3; $i++) { $x = $i; }
    echo $i;
    echo $x;
    foreach ($l as $k => $v) { $y = $v; }
    echo $k; echo $v; echo $y;
    while ($n-- > 0) { $w = 1; }
    echo $w;
    if ($n) { $z = 1; }
    echo $z;
    do { $q = 1; } while ($n);
    echo $q;
    for ($j = 0, $m = 5; $j < $m; $j++) {}
    echo $m;
  }
}
