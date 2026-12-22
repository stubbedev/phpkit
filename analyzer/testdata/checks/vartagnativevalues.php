<?php
namespace VarTagNativeValues;
class P { public int $i; public ?P $p; public array $a; /** @var string */ public $doc; public static int $si; function s(): string { return ''; } function self(): static { return $this; } /** @return int */ function d() { return 1; } function it(): iterable { return []; } function n(): ?string { return null; } }
class Q extends P {} class R {} interface I {}
/** @template T */ class Box {}
function ints(): int { return 1; } function arr(): array { return []; } function vd(): void {} function bx(): Box { return new Box; }
function f(P $o, int $i, string $s, array $arr, ?int $ni, int|string $u, bool $b, float $fl, mixed $m, $x, callable $c, \Closure $cl, I $iface, iterable $it): void {
 /** @var string $a */ $a = $o->i;
 /** @var positive-int $a */ $a = $o->i;
 /** @var int|null $a */ $a = $o->i;
 /** @var Q $a */ $a = $o->p;
 /** @var R $a */ $a = $o->p;
 /** @var P $a */ $a = $o->p;
 /** @var list<int> $a */ $a = $o->a;
 /** @var string[] $a */ $a = $o->a;
 /** @var \ArrayObject $a */ $a = $o->a;
 /** @var int $a */ $a = $o->doc;
 /** @var string $a */ $a = P::$si;
 /** @var int $a */ $a = $o->s();
 /** @var class-string $a */ $a = $o->s();
 /** @var Q $a */ $a = $o->self();
 /** @var string $a */ $a = $o->d();
 /** @var list<int> $a */ $a = $o->it();
 /** @var string $a */ $a = $o->n();
 /** @var int $a */ $a = $o->n();
 /** @var string $a */ $a = ints();
 /** @var int $a */ $a = $i;
 /** @var string $a */ $a = $i;
 /** @var string $a */ $a = $ni;
 /** @var string $a */ $a = $u;
 /** @var float $a */ $a = $i;
 /** @var int $a */ $a = $fl;
 /** @var float $a */ $a = $i + 1;
 /** @var int $a */ $a = $i . 's';
 /** @var non-empty-string $a */ $a = $i . 's';
 /** @var string $a */ $a = $i ? 1 : 2;
 /** @var string $a */ $a = $i ? $o : null;
 /** @var string $a */ $a = strlen($s);
 /** @var int $a */ $a = count($arr);
 /** @var string $a */ $a = $arr['x'];
 /** @var int $a */ $a = $b;
 /** @var true $a */ $a = $b;
 /** @var string $a */ $a = $m;
 /** @var string $a */ $a = $x;
 /** @var callable-string $a */ $a = $c;
 /** @var callable(int): int $a */ $a = $cl;
 /** @var \Closure(int): int $a */ $a = $cl;
 /** @var I&P $a */ $a = $o;
 /** @var I $a */ $a = $o;
 /** @var P $a */ $a = $iface;
 /** @var P&I $a */ $a = $iface;
 /** @var object $a */ $a = $o;
 /** @var mixed $a */ $a = $o;
 /** @var Box<int> $a */ $a = bx();
 /** @var Box<int> $a */ $a = new Box;
 /** @var \Traversable<int> $a */ $a = $it;
 /** @var array<int> $a */ $a = $it;
 /** @var int $a */ $a = $it;
 /** @var array{a: int} $a */ $a = $arr;
 /** @var array{a: int} $a */ $a = ['a' => $i];
 /** @var array{a: string} $a */ $a = ['a' => $i];
 /** @var list<string> $a */ $a = [$i, $i];
 /** @var string $a */ $a = (int) $s;
 /** @var string $a */ $a = !$s;
 /** @var string $a */ $a = $i > 1;
 /** @var string $a */ $a = function (): void {};
 /** @var callable $a */ $a = fn (): int => 1;
 /** @var int $a */ $a = clone $o;
 /** @var Q $a */ $a = clone $o;
 /** @var array<int, string> $a */ $a = explode(',', $s);
 /** @var non-empty-list<string> $a */ $a = explode(',', $s);
 /** @var list<int> $a */ $a = explode(',', $s);
 /** @var int $a */ $a = $ni ?? 's';
 /** @var array<string, int> $a */ $a = array_flip($arr);
 /** @var int $a */ $a = json_decode($s);
 /** @var string|false $a */ $a = file_get_contents($s);
 /** @var string $a */ $a = file_get_contents($s);
 /** @var int $a */ $a = match (true) { $b => 1, default => 's' };
 /** @var int $a */ $a = -$i;
 /** @var string $a */ $a = "a$i";
 /** @var numeric-string $a */ $a = "a$i";
 /** @var int $a */ $a = vd();
 /** @var array<string, array<int>> $a */ $a = $arr;
 if ($o instanceof Q) { /** @var P $a */ $a = $o; }
 if (is_string($u)) { /** @var int $a */ $a = $u; /** @var string $a */ $a = $u; }
 /** @var int $a */ $a = $d = $s;
 /** @var string $a */ $a = $i++;
 /** @var \Exception $a */ $a = new \RuntimeException;
}
function g(int $i, string $s, ?P $np, iterable $it, array $arr, \Countable&I $ci): void {
 foreach ($arr as $k => $v) { /** @var int $a */ $a = $k; /** @var int $b */ $b = $v; }
 if ($i === 1 || $i === 2) { /** @var int $a */ $a = $i; /** @var int<1, 5> $a */ $a = $i; }
 /** @var P $a */ $a = $np;
 if ($np !== null) { /** @var P|null $a */ $a = $np; }
 /** @var P $a */ $a = $np?->p;
 /** @var I $a */ $a = $ci;
 /** @var \Countable $a */ $a = $ci;
 /** @var string $a */ $a = $it === [] ? 'a' : 1;
 /** @var string $a */ $a = __LINE__;
 /** @var int $a */ $a = __LINE__;
 /** @var int $a */ $a = $i <=> 2;
 /** @var string $a */ $a = PHP_INT_MAX;
 /** @var non-empty-array<string, int> $a */ $a = $_GET;
 /** @var int $a */ $a = $undefined;
 $c = 5; /** @var int $a */ $a = $c; /** @var string $a */ $a = $c;
 $c = [1, 2]; /** @var list<int> $a */ $a = $c; /** @var list<string> $a */ $a = $c; /** @var array<int> $a */ $a = $c; /** @var array{int, int} $a */ $a = $c;
 static $st = 1; /** @var string $a */ $a = $st;
 /** @var list<string> $a */ $a = $c + [1];
 /** @var array<string> $a */ $a = [...$arr];
 /** @var array<string> $a */ $a = array_merge($arr, ['a']);
 /** @var array<string, string> $a */ $a = array_map(fn ($x) => (string) $x, $arr);
 /** @var int|false $a */ $a = strpos($s, 'a');
 /** @var bool $a */ $a = strpos($s, 'a');
 /** @var \DateTimeImmutable $a */ $a = \DateTimeImmutable::createFromFormat('Y', $s);
 /** @var \DateTime $a */ $a = \DateTimeImmutable::createFromFormat('Y', $s);
 /** @var resource $a */ $a = fopen($s, 'r');
 /** @var int $a */ $a = $s[0];
 /** @var numeric-string $a */ $a = $s[0];
 /** @var array<int> $a */ $a = $np;
 $bx = new Box; /** @var Box<int> $a */ $a = $bx; $q = new Q; /** @var P $a */ $a = $q;
 /** @var iterable<P> $a */ $a = new \ArrayObject([$np]); $ao = new \ArrayObject([$i]); /** @var iterable<string> $a */ $a = $ao; /** @var \ArrayObject<int, string> $a */ $a = $ao;
}
