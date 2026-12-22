<?php
namespace Propertyoverwrites;
class N {}
interface V {}
class Sink { public function __construct(?int &$i, ?\Closure &$r, array &$d) {} public function m(?int &$i): void {} public static function s(?int &$i): void {} }
function byref(?int &$i): void {}
class U {
  /** @var array[] */
  public $attrs = [];
  /** @var list<V> */
  private array $vis = [];
  /** @var int<0, max> */
  private int $pend = 0;
  private int $idx = 0;
  private string $str = '';
  private array $data = [];
  private ?\Closure $rep = null;
  /** @var (callable(\Throwable, int): bool)|null */
  private $cb = null;
  /** @var array<int, string> */
  private array $stack = [];
  /** @var array<class-string, true> */
  private array $checked = [];
  public function g1(string $a, \Closure $h): void { $this->attrs[$a] = $h; }
  public function g2(string $a, int $h): void { $this->attrs[$a] = $h; }
  public function g3(string $a): void { $this->checked[$a] = true; }
  public function d(V ...$v): void { $this->vis = $v; }
  public function i1(): void { $this->pend--; }
  public function i2(): void { --$this->pend; }
  public function i3(): void { $this->pend++; }
  public function i4(): void { $this->pend -= 1; }
  public function e1(): void { new Sink($this->idx, $this->rep, $this->data); }
  public function e2(Sink $s): void { $s->m($this->idx); }
  public function e3(): void { Sink::s($this->idx); byref($this->idx); }
  public function f1(?object $o): mixed { return $o?->maxWait ?? null; }
  public function f2(object $o): mixed { return $o->maxWait ?? null; }
  public function f3(object $o): mixed { return $o->maxWait; }
  public function f4(?object $o): mixed { return $o?->maxWait; }
  public function f5(?U $o): mixed { return $o?->maxWait ?? null; }
  public function f6(object $o): mixed { return isset($o->maxWait) ? $o->maxWait : 1; }
  /** @param string|object $o */
  public function f7($o): mixed { return $o->maxWait; }
  public function c1(?\Throwable $t): void { if ($this->cb) { call_user_func($this->cb, $t, 1); ($this->cb)($t, 1); } }
  /** @param callable(\Throwable): bool $c */
  public function c2(callable $c, ?\Throwable $t): void { call_user_func($c, $t); call_user_func($c, 1); call_user_func($c); call_user_func_array($c, [1]); }
  /** @param \Closure(\Throwable): bool $c */
  public function c3($c, \Exception|\Closure $t): void { call_user_func($c, $t); call_user_func($c, 1); }
  /** @param iterable<string> $it @param callable|string $cs @param array|\Closure $ac */
  public function k(iterable $it, $cs, $ac, callable $cc): void { count($it); count($ac); count($cc); count($cs); $this->t($cs); $this->t($cc); $this->t($ac); }
  /** @param array|int|string|null $x */
  public function t($x): void {}
  /** @param 0|1|2 $x */
  public function lit(int $x): void {}
  public function li(int $m): void { $this->lit($m); }
  /** @param array{string, int}[] $defs */
  public function me(mixed $m, $im): void {
    if (method_exists($m, 'handle')) { $m->handle(); }
    if (method_exists($im, 'handle')) { $im->handle(); }
    $q = method_exists($im, 'handle') ? 'handle' : 'x'; $im->{$q}();
  }
  public function me2(mixed $m): void {
    if (!$m) { return; }
    if (method_exists($m, 'handle')) { $m->handle(); }
  }
  public function tl(\Transliterator $t): void {
    $this->rm('x', static fn (array $m): string => $t->transliterate($m[0]));
    $f = static fn (array $m): string => $t->transliterate($m[0]);
    $f = static fn (string $m): string => $t->transliterate($m);
    $f = static function (array $m) use ($t): string { return $t->transliterate($m[0]); };
  }
  public function rm(string $r, callable|string $c): static { return $this; }
  public function pop(string $s): void { $this->stack[] = $s; array_pop($this->stack); array_shift($this->stack); }
  /** @param int|N $s */
  public function pop2($s): void { $this->stack[] = $s; array_pop($this->stack); }
  public function loc(): void { $p = setlocale(LC_CTYPE, 0); setlocale(LC_CTYPE, $p); }
  /** @param array|\Closure|string $i */
  public function cb($i): void { $this->cbt($i); }
  /** @param \Closure|string $i */
  public function cbt($i): void {}
}
class Cu {
  /** @param callable(int $a, string $b=, bool ...$c): int $f @param \Closure(): void $v */
  public function a(callable $f, \Closure $v, callable $any, mixed $m, ?\Closure $n): void {
    call_user_func($f, 'x'); call_user_func($f); call_user_func($f, 1, 2, 3); call_user_func($f, ...[1, 2]);
    call_user_func('strlen', 1); call_user_func('strlen'); call_user_func_array('strlen', [1]); call_user_func([$this, 'm1'], 'x'); call_user_func_array([$this, 'm1'], ['x']); call_user_func([$this, 'm1']);
    $x = call_user_func($v); call_user_func($v, 1); call_user_func($any, 1); call_user_func('Propertyoverwrites\Cu::s1', 1); call_user_func([self::class, 's1'], 1); call_user_func($m, 1);
    call_user_func_array(fn (int $i) => $i, ['x']); call_user_func('nofn', 1); call_user_func($f(...), 'x');
  }
  public function m1(int $i): void {}
  public static function s1(string $i): void {}
}
class Inv { public function __invoke(int $x): void {} }
