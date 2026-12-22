<?php

namespace Inspect\ClosureUsages;

function seen(mixed $v): void
{
    echo gettype($v);
}
function iterated(): void
{
    $fs = ['a' => function ($x) {
        seen($x);
    }, 'b' => fn($y) => seen($y)];
    foreach ($fs as $f) {
        $f(1);
    }
}
function offset(): void
{
    $fs = ['a' => function ($x) {
        seen($x);
    }, 'b' => function ($x) {
        seen($x);
    }];
    $fs['a'](1);
    $fs['b']('s');
}
function offsetDynamic(string $k): void
{
    $fs = ['a' => function ($x) {
        seen($x);
    }, 'b' => function ($x) {
        seen($x);
    }];
    $fs[$k](1);
}
function copied(): void
{
    $fs = ['a' => function ($x) {
        seen($x);
    }];
    $gs = $fs;
    $gs['a'](1);
}
function copiedVar(): void
{
    $f = function ($x) {
        seen($x);
    };
    $g = $f;
    $g(1);
}
function spread(): void
{
    $fs = ['a' => function ($x) {
        seen($x);
    }];
    $gs = [...$fs, 'c' => 1];
    $gs['a'](1);
}
function captured(): void
{
    $fs = ['a' => function ($x) {
        seen($x);
    }];
    $h = function () use ($fs) {
        $fs['a'](1);
    };
    $h();
}
function capturedVar(): void
{
    $f = function ($x) {
        seen($x);
    };
    $h = function () use ($f) {
        $f(1);
    };
    $h();
}
function capturedArrow(): void
{
    $f = function ($x) {
        seen($x);
    };
    $h = fn() => $f(1);
    $h();
}
function coalesced(?\Closure $f): void
{
    $f ??= function ($x) {
        seen($x);
    };
    $f(1);
}
/** @param array<string, callable(int): void> $o */
function coalescedOffset(array $o): void
{
    $o['a'] ??= function ($x) {
        seen($x);
    };
    $o['a'](1);
}
function vartag(): void
{
    /** @var callable(int): void $f */
    $f = function ($x) {
        seen($x);
    };
    /** @var array<string, callable(int): void> $fs */
    $fs = ['a' => function ($x) {
        seen($x);
    }];
    /** @var \Closure(string): void */
    $g = function ($x) {
        seen($x);
    };
    $f(1);
    $fs['a'](1);
    $g('a');
}
/** @param callable(int): void $c */
function takes(callable $c): void
{
}
/** @param array<callable(int): void> $c */
function takesAll(array $c): void
{
}
function passed(): void
{
    $f = function ($x) {
        seen($x);
    };
    takes($f);
    $fs = ['a' => function ($x) {
        seen($x);
    }];
    takesAll($fs);
    $gs = ['a' => function ($x) {
        seen($x);
    }];
    takes($gs['a']);
    $hs = ['a' => function ($x) {
        seen($x);
    }];
    foreach ($hs as $h) {
        takes($h);
    }
    $is = [function ($x) {
        seen($x);
    }];
    $i = $is[0];
    $i(1);
    $js = [];
    $js[] = function ($x) {
        seen($x);
    };
    foreach ($js as $j) {
        $j(1);
    }
    $ks = [];
    $ks['a'] = function ($x) {
        seen($x);
    };
    $ks['a'](1);
    [$l] = [function ($x) {
        seen($x);
    }];
    $l(1);
    $ms = [function ($x) {
        seen($x);
    }];
    [$m] = $ms;
    $m(1);
    $ns = [[function ($x) {
        seen($x);
    }]];
    $ns[0][0](1);
    $os = [[function ($x) {
        seen($x);
    }]];
    foreach ($os as $o) {
        foreach ($o as $p) {
            $p(1);
        }
    }
    $rs = [function ($x) {
        seen($x);
    }];
    array_map(fn($r) => $r(1), $rs);
    $ss = [function ($x) {
        seen($x);
    }];
    call_user_func($ss[0], 1);
    $ts = [function ($x) {
        seen($x);
    }];
    $t = $ts[0] ?? null;
    if ($t) {
        $t(1);
    }
}
class H
{
    public $p;
    public mixed $m;
    /** @var array<mixed> */
    public array $a = [];
}
function a1(): void
{
    $d3 = function ($x) use (&$d3) {
        seen($x);
        if ($x) {
            $d3(false);
        }
    };
    $d3(1);
}
function a2(): void
{
    $d3 = null;
    $d3 = function ($x) use (&$d3) {
        seen($x);
        if ($x > 0) {
            $d3($x - 1);
        }
    };
    $d3(1);
}
function a3(): void
{
    $d3 = function ($x) use (&$d3) {
        seen($x);
        foreach ($x as $y) {
            $d3($y);
        }
    };
    $d3([[1], [[2]]]);
}
function a4(H $h): void
{
    $f = function ($x) {
        seen($x);
    };
    $h->a[] = $f;
    $f(1);
}
function a5(H $h): void
{
    $f = function ($x) {
        seen($x);
    };
    $h->a['k']['z'] = $f;
    $f(1);
}
function a7(H $h): void
{
    $f = function ($x) {
        seen($x);
    };
    [$h->p, $z] = [$f, 1];
    $f(1);
}
function a8(): void
{
    $f = function ($x) {
        seen($x);
    };
    $g = function ($y) use ($f) {
        seen($y);
        $f($y);
    };
    $g(1);
}
function a9(): void
{
    $f = function ($x) {
        seen($x);
        return $x;
    };
    $g = function ($y) {
        seen($y);
    };
    $g($f(1));
}
function b4(): void
{
    $f = function ($x) {
        seen($x);
    };
    $f->bindTo(null);
    $f(1);
}
function b5(array $l): void
{
    usort($l, $f = function ($x, $y) {
        seen($x);
        return 1;
    });
    $f(1, 2);
}
/** @param array<int, string> $l */
function b6(array $l): void
{
    $f = function ($x, $y) {
        seen($x);
        return 1;
    };
    usort($l, $f);
}
function b8(): \Generator
{
    $f = function ($x) {
        seen($x);
    };
    yield $f;
    $f(1);
}
function b9(): array
{
    $f = function ($x) {
        seen($x);
    };
    $f(1);
    return ['a' => $f];
}
function c1(H $h, bool $b): void
{
    $f = $b ? function ($x) {
        seen($x);
    } : $h->m;
    $f(1);
}
function c2(H $h, bool $b): void
{
    $f = function ($x) {
        seen($x);
    };
    $g = $b ? $f : $h->m;
    $g('a');
    $f(1);
}
function c3(H $h): void
{
    $f = function ($x) {
        seen($x);
    };
    $f(1);
    echo $f;
    throw $f;
}
function c4(H $h): void
{
    $f = function ($x) {
        seen($x);
    };
    $f(1);
    $g = clone $f;
    $g('a');
    $z = $f instanceof \Closure;
    $q = $f === $g;
}
function c5(): void
{
    $f = function ($x) {
        seen($x);
    };
    $f(1);
    $o = new \ArrayObject([$f]);
    foreach ($o as $z) {
        $z(2);
    }
}
function c6(): void
{
    foreach ([function ($x) {
        seen($x);
    }, function ($x) {
        seen($x);
    }] as $f) {
        $f(1);
    }
}
function c7(): void
{
    $fs = [];
    foreach ([1, 2] as $i) {
        $fs[] = function ($x) use ($i) {
            seen($x);
        };
    }
    foreach ($fs as $f) {
        $f('s');
    }
}
function c8(): void
{
    $f = static fn(int $a, $b) => seen($b);
    $f(1, 's');
}
function d1(): void
{
    $f = function ($x) {
        seen($x);
    };
    $c = function () use (&$f) {
        $f(1);
    };
    $c();
}
function d2(): void
{
    $f = function ($x) {
        seen($x);
    };
    for ($i = 0; $i < 3; $i++) {
        $f($i);
    }
}
function d3(): void
{
    $a = ['f' => function ($x) {
        seen($x);
    }];
    $a['f'] = 1;
    $a['g'] = function ($x) {
        seen($x);
    };
    $a['g'](1);
}
function d4(): void
{
    $f = function ($x) {
        seen($x);
    };
    global $z;
    $f(1);
}
function d5(\Closure $o): void
{
    $a = [function ($x) {
        seen($x);
    }];
    $a[] = $o;
    foreach ($a as $f) {
        $f(1);
    }
}
function d6(): void
{
    $f = function ($x) {
        seen($x);
    };
    $f();
}
function d7(): void
{
    $f = function ($x) {
        seen($x);
    };
    if (rand(0, 1)) {
        $f = null;
    }
    $f(1);
    $f?->call(1);
}
function d8(?callable $c): void
{
    $f = $c ?? function ($x) {
        seen($x);
    };
    $f(1);
}
function d9(?callable $c): void
{
    $c = $c ?: function ($x) {
        seen($x);
    };
    $c(1);
}
function e1(): void
{
    $f = $g = function ($x) {
        seen($x);
    };
    $f(1);
    $g('s');
}
class K
{
    /** @var array<string, callable(int): void> */
    private array $h = [];
    private $u;
    /** @param array<string, callable(int): void> $h */
    function __construct(array $h = [])
    {
        $this->h = $h;
    }
    function s(): void
    {
        $a = ['a' => function ($x) {
            seen($x);
        }];
        $this->h = $a;
        $b = ['b' => fn($x) => seen($x)];
        new self($b);
        $c = fn($x) => seen($x);
        self::t($c);
        $this->u = ['z' => fn($x) => seen($x)];
    }
    /** @param \Closure(string, int): void $c */
    static function t(\Closure $c): void
    {
    }
    /** @return array{a: \Closure(int): void, b: \Closure(string): void} */
    function r(): array
    {
        $a = fn($x) => seen($x);
        $r = ['a' => $a, 'b' => fn($x) => seen($x)];
        return $r;
    }
}
