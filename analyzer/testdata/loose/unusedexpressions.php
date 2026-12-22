<?php
namespace Unusedexpressions;
#[\Attribute]
class At { public function __construct(public int $i = 0, public string $s = '') {} }
class T { public function z(): void {} }
class U {
  public int $aa = 1;
  /** @var array<int, int> */
  /** @var int|null */
  private $nd = null;
  private ?string $str = null;
  private function k(): int { return rand(); }
  /** @param int|string $u */
  public function co($u, int|string $v, ?string $s): void {
    $this->nd ??= $u;
    $this->nd ??= $v;
    $this->str ??= $s;
  }
  public function im(int $i): void {
    $this->ints[$this->k()] = 'a';
    $this->ints[$this->k()][$i] = 1;
    $this->ints[$i][$i] = 1;
    $this->ints[$this->k()][] = 1;
  }
  /** @param T|U $tu @param callable $c */
  public function ca($tu, bool $b, array $arr, string $s): void {
    $this->cb([$tu, 'z']); $this->cb([$tu, 'k']); $this->cl($arr);
  }
  /** @param callable $c */
  public function cb($c): void {}
  public function cl(\Closure $c): void {}
  public function un(bool $b, int $i): void {
    $b && time();
    $b || time();
    $b and strlen('a');
    new class {};
    new class { public function __construct() { echo 1; } };
    (fn() => 1)();
    (function () { return 1; })();
    (function () { echo 1; })();
    $b ? time() : strlen('a');
    $b ? 1 : 2;
    $b && $i;
    $b && $i++;
    $b ?? time();
    (fn() => print 1)();
    -$i;
    clone $this;
    strlen('a') + 1;
    $this->k() + 1;
  }
  public function rf(array $a): void {
    $f = function (&$x): void { $x++; }; $f($this->str);
    $g = function (&$x) { dump($x); $x++; }; array_walk($a, function (&$v, $k) { $v++; });
    array_reduce($a, function (&$c, $v) { $c++; return $c; }, [0, 1]);
  }
}
class V2 { public static int $s = 0; public ?int $q = null;
  /** @param pure-callable(): int $p */
  public function a(bool $b, callable $p, \Closure $c, array $a, ?V2 $o): void {
    $p(); $c();
    $b && $p();
    $b && $c();
    $b && file_exists('x');
    $b && rand();
    $b && mt_srand(1);
    $b && self::$s;
    $b && count($a);
    $b && date('Y');
    $b && getenv('x');
    (function () use (&$a) { $a = []; })();
    (function () use ($a) { $a = []; })();
    $f = fn () => time(); $f();
    $g = fn () => 1; $g();
    $h = fn () => rand(); $h();
    (fn () => throw new \Exception)();
    (fn (int $x) => $x)(1);
    $b ? $f() : 1;
    $b ? $h() : 1;
    $b && $o?->q;
    $b && new class {};
    'strlen'('a');
    [$this, 'pp']();
    is_dir('x') || mkdir('x');
    $b ?: time();
    array_map(fn ($x) => $x, $a) ?: 1;
    array_map(fn ($x) => print $x, $a) ?: 1;
    $b && microtime(true);
    $b && filemtime('x');
    $this->q ??= 'x';
    self::$s ??= 'x';
    $o->q ??= $b ? 1 : 'x';
  }
  private function pp(): int { return 1; }
}
