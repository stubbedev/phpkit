<?php
namespace MixedClosures;
function h(callable $f): void {}
/** @param callable(int): mixed $f */ function hh(callable $f): void {}
class A { public mixed $m; public ?A $o = null; /** @var array<string, mixed> */ public array $arr = [];
  public function get(): mixed { return 1; }
  /** @return mixed */ public function getd() { return 1; }
  public function un() { return $this->m; }
  public static function st(): mixed { return 1; }
  public static function stu() { return $_GET['a']; }
  /** @template T @param T $t @return T */ public static function id($t) { return $t; }
  public function t(mixed $m, bool $b, \Closure $c, callable $k, array $l, string $s, object $ob): void {
    h(fn () => $m);
    h(fn () => $b ? $m : null);
    h(fn () => $b ? $m : 1);
    h(fn () => $b ? $m : 'a');
    h(fn () => $b ? $m : []);
    h(fn () => $b ? $m : new A);
    h(fn () => $m ?? null);
    h(fn () => $m ?? 1);
    h(fn () => $m ?: 1);
    h(fn () => $this->get());
    h(fn () => $this->getd());
    h(fn () => $this->un());
    h(fn () => self::st());
    h(fn () => self::stu());
    h(fn () => self::id($m));
    h(fn () => $c());
    h(fn () => $k());
    h(fn () => $k(...$l));
    h(fn () => $l['a']);
    h(fn () => $this->arr['a']);
    h(fn () => $this->arr['a'] ?? null);
    h(fn () => call_user_func($k));
    h(fn () => call_user_func($c, 1));
    h(fn () => $m->foo());
    h(fn () => $m->foo);
    h(fn () => $m::foo());
    h(fn () => $s::foo());
    h(fn () => $ob->foo());
    h(fn () => $this->o?->get());
    h(fn () => $this->o?->m);
    h(fn () => (int) $m);
    h(fn () => $m + 1);
    h(fn () => $m + $m);
    h(fn () => $x = $m);
    h(fn () => match (true) { $b => $m, default => 1 });
    h(fn () => match (true) { $b => $m, default => throw new \Exception });
    h(fn () => json_decode('a'));
    h(fn () => unserialize('a'));
    h(fn () => array_shift($l));
    h(fn () => end($l));
    h(fn () => reset($l));
    h(fn () => current($l));
    h(fn () => array_pop($l));
    h(fn ($z) => $z);
    h(fn (mixed $z) => $z);
    h(fn (...$z) => $z[0]);
    h(fn () => value($m));
    h(function () use ($m, $b) { if ($b) { return $m; } return null; });
    h(function () use ($m, $b) { if ($b) { return $m; } return 1; });
    h(function () use ($m, $b) { if ($b) { return $m; } });
    h(function () use ($m, $b) { if ($b) { return; } return $m; });
    h(function () use ($m) { if ($m === null) { return $m; } return $m; });
    h(function () use ($m) { if (is_array($m)) { return $m; } return $m; });
    h(function () use ($m) { if (is_array($m) && isset($m['c'])) { $m['c'] = 1; } return $m; });
    h(function () use ($m, $b) { if ($b) { $m = 1; } return $m; });
    h(function () use ($m) { if (!$m) { return $m; } return $m; });
    h(function () use ($m) { yield $m; });
    hh(fn ($z) => $m);
    hh(fn () => $this->get());
  }
}
class Q { public static function create(\Closure $c): self { return new self; } /** @return $this */ public function with(int $i) { return $this; } public function un() { return $_GET['a']; } public function vo(): void {} public ?int $p = 1; }
class Narrowed {
  public function t(mixed $m, \Closure|string $c): void {
    $callback = $c instanceof \Closure ? $c : fn ($p): bool => $p->c === $c;
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; return $job->with(1); });
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; return $job->with('a'); });
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; return $job->nope('a'); });
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; return $job->un(); });
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; return $job->p; });
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; $z = $job->with(1); return $z; });
    h(function ($job) { $job = $job instanceof \Closure ? Q::create($job) : $job; $z = $job->vo(); return $z; });
    h(function ($pair) use ($callback) { return $callback($pair[0], $pair[1]); });
    h(fn ($pair) => $callback($pair));
    h(fn ($result, $value) => is_null($result) ? $value : $result);
    h(fn ($result, $value) => is_null($result) || $value < $result ? $value : $result);
    h(fn ($result, $value) => $value < $result ? $value : $result);
    h(fn ($result, $value) => $result ? $value : $result);
    h(fn ($result) => $result ? $result : $result);
    h(fn ($result) => is_null($result) ? $result : $result);
    h(fn ($result) => is_null($result) || $m ? $result : $result);
    h(function () use ($m) { if (!$m) { return $m; } return $m; });
    h(function () use ($m) { if ($m) { return 1; } return $m; });
    h(function () use ($m) { if ($m) { } return $m; });
    h(function () use ($m) { if ($m === null) { } return $m; });
    h(function () use ($m) { if (is_array($m)) { } return $m; });
    h(function () use ($m) { if (is_array($m) && $m) { } return $m; });
    h(function () use ($m) { if (is_array($m)) { $m['a'] = 1; } return $m; });
    h(function () use ($m) { if (is_array($m)) { $m = 1; } return $m; });
    h(function () use ($m) { if (is_array($m) && isset($m['c'])) { } return $m; });
    h(function () use ($m) { if (is_array($m) && isset($m['c'])) { $m['c'] = 1; } return $m; });
    h(function () use ($m) { if (is_array($m) && isset($m['c']) && is_resource($m['c'])) { $m['c'] = 1; } return $m; });
    h(function () use ($m) { while ($m instanceof \Closure) { $m = $m(); } return $m; });
    h(function () use ($m) { while ($m instanceof \Closure) { $m = $m(); } if ($m instanceof Q && $m->p) { $m->vo(); } return $m; });
    h(function () use ($m) { if ($m instanceof Q && $m->p) { $m->vo(); } return $m; });
    h(function () use ($m) { if ($m instanceof Q) { $m->vo(); } return $m; });
    h(function () use ($m) { if ($m instanceof Q) { return $m; } return $m; });
  }
}
/** @param mixed $a
 @param mixed $b
 @param mixed $c
 @param mixed|null $d */
function defaults($a, $b = null, $c = 1, $d = 2, $e = null, $f = 1, $g = [], $i = 'a', mixed $j = null, mixed $k = 1, $l = NULL, $n = PHP_VERSION): void {
    h(fn () => $a);
    h(fn () => $b);
    h(fn () => $c);
    h(fn () => $d);
    h(fn () => $e);
    h(fn () => $f);
    h(fn () => $g);
    h(fn () => $i);
    h(fn () => $j);
    h(fn () => $k);
    h(fn () => $l);
    h(fn () => $n);
    h(fn ($x = null) => $x);
    h(fn ($x = 1) => $x);
    h(function ($x = 1) { return $x; });
    h(function ($x = null) { return $x; });
    if ($e) {} h(fn () => $e);
    if ($e === null) { $e = $a; } h(fn () => $e);
}
/** @return mixed|null */ function r() { return $_GET['a']; }
/** @return null|mixed */ function r2() { return $_GET['a']; }
/** @return mixed|int */ function r3() { return $_GET['a']; }
/** @return ?mixed */ function r4() { return $_GET['a']; }
class Declared { /** @var mixed|null */ public $p; /** @var mixed */ public $q = null; /** @var array<string, mixed|null> */ public array $r = []; public $s; public $u = null; public $v = 1;
function t(): void {
    h(fn () => r());
    h(fn () => r2());
    h(fn () => r3());
    h(fn () => r4());
    h(fn () => $this->p);
    h(fn () => $this->q);
    h(fn () => $this->r['a']);
    h(fn () => $this->s);
    h(fn () => $this->u);
    h(fn () => $this->v);
}}
