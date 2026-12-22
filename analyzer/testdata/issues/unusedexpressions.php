<?php

namespace App\UnusedExpressions;

final class P { public int $x = 1; public static int $s = 1; public function __toString(): string { return ''; } public function m(): int { return 1; } /** @phpstan-pure */ public function pure(): int { return 1; } }
final class Inv { public function __invoke(): int { return 1; } }
final class Mg { public function __get(string $n): mixed { return 1; } }
final class Ctor { public function __construct() { echo 1; } }
/** @phpstan-pure */ function pure(): int { return 1; }
/** @phpstan-pure */ function pv(int $i): int { return $i; }
/** @phpstan-pure
 * @throws \Exception */ function throwing(): int { throw new \Exception; }
/** @phpstan-impure */ function impure(): int { return 1; }
function plain(): int { return 1; }
/** @param \Closure(): int $c
 * @param pure-callable(): int $pc
 * @param \ArrayAccess<int,int> $aa */
function f(int $i, bool $b, P $p, ?P $np, Inv $inv, Mg $mg, \Closure $c, callable $pc, string $s, array $arr, \ArrayAccess $aa, mixed $m): void {
    $b && $x = 1;
    $b and $x2 = 1;
    $b or $p->x = 1;
    $b xor $x3 = 1;
    $b && $i++;
    $b and $i++;
    $b and ++$i;
    $b and $p->x++;
    $b && $p->x = 2;
    $b && strlen($s);
    $b && rand();
    $b && pure();
    $b && impure();
    $b && plain();
    $b && throwing();
    $b && $p->m();
    $b && $p->pure();
    $b && $c();
    $b && $pc();
    $c();
    $inv();
    $b && $inv();
    $_GET;
    $_GET['x'];
    P::$s;
    `ls`;
    $b ? 1 : exit;
    $b && exit;
    $b && throw new \Exception;
    $b || die;
    (string) $p;
    "a$p";
    'a' . $p;
    $p . 'x';
    $mg->foo;
    $np?->x;
    $i / 0;
    $i / $i;
    $i % $i;
    $i % 2;
    $i / 2;
    intdiv($i, $i);
    match ($i) { 1 => 2 };
    match ($i) { 1 => 2, default => 3 };
    $b && match (true) { default => exit };
    clone $p;
    new P;
    $b && new Ctor;
    $b ? $x = 1 : $x = 2;
    $b ? $x = 1 : 2;
    $b ?: 1;
    $b ? pure() : 1;
    $x ?? $x = 1;
    $s ?? null;
    [$x = 1];
    [pure()];
    pure() + 1;
    plain() + 1;
    impure() + 1;
    -plain();
    @$arr['x'];
    @plain();
    @pure();
    (function () { echo 1; })();
    function () use (&$i) { echo 1; };
    fn() => exit;
    static fn() => 1;
    print 'x';
    !print 'x';
    $i > 3;
    $i === 3;
    $m['x']['y'];
    $p->{$s};
    $arr;
    ($i);
    ($b && $i);
    include 'x.php';
    $b && include 'x.php';
    strlen(...);
    $p->m(...);
    isset($arr['x']);
    $b && ($b || $i);
    $b && ($b || $x = 1);
    $b & $i;
    $s instanceof P;
    P::class;
    $p::class;
    __LINE__;
    yieldless();
    <<<X
    a
    X;
    \define('X1', 1);
    $b && \define('X2', 1);
    unknown_fn() + 1;
    $m->foo;
    $m->foo();
    $b && $m->foo();
    \is_string($m) && $s;
    \assert($b) && $s;
}
