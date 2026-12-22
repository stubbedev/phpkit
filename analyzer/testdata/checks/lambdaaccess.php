<?php

namespace Checks\LambdaAccess;

class P
{
    protected readonly int $q;
    public function __construct()
    {
        $this->q = 1;
        $f = function (): void {
            $this->q = 2;
        };
        $f();
    }
}
class R
{
    private readonly int $a;
    public readonly int $b;
    public function __construct()
    {
        $this->a = 1;
        $this->b = 1;
        $f = function (): void {
            $this->a = 2;
        };
        $g = fn() => $this->a = 3;
        $f();
        $g();
    }
    public function m(): void
    {
        $f = function (): void {
            $this->a = 2;
        };
        $g = fn() => $this->a = 3;
        $f();
        $g();
        $this->a = 4;
    }
    public static function n(self $s): void
    {
        $f = function () use ($s): void {
            $s->a = 2;
            $s->b = 3;
        };
        $f();
    }
    public function __clone()
    {
        $f = function (): void {
            $this->a = 2;
        };
        $f();
        $this->a = 3;
    }
    public function __unserialize(array $d): void
    {
        $f = function (): void {
            $this->a = 2;
        };
        $f();
        $this->a = 3;
    }
    public function r(): int
    {
        return $this->a;
    }
}
function out(R $r): void
{
    $f = function () use ($r) {
        $r->b = 1;
    };
    $f();
    $r->b = 2;
}
final class W
{
    public function __construct(private readonly int $a, private readonly self $o, public readonly \ArrayObject $ao)
    {
        $o->a = 1;
        $x = $this;
        $x->a = 2;
        $this->init();
        $f = function (self $s) {
            $s->a = 3;
        };
        $f($o);
        echo $this->a, $this->o->a;
        $this->ao['x'] = 1;
    }
    private function init(): void
    {
        $this->a = 1;
        $f = fn() => $this->a = 2;
        $f();
    }
    public function off(): void
    {
        $this->ao['x'] = 1;
        $f = function () {
            $this->ao['y'] = 2;
        };
        $f();
        $y = $this;
        $y->a = 3;
    }
}
class Base
{
    protected function __construct(protected readonly int $z)
    {
    }
    private int $priv = 1;
    public function gp(): int
    {
        return $this->priv;
    }
}
class Sub extends Base
{
    public function s(): void
    {
        $f = function () {
            $this->z = 1;
        };
        $f();
    }
}
$g = function (Base $b) {
    return $b->priv;
};
$g2 = fn(Base $b) => $b->priv;
$g3 = \Closure::bind(function (Base $b) {
    return $b->priv;
}, null, Base::class);
$g4 = \Closure::bind(fn(Base $b) => $b->priv, null, Base::class);
$g5 = function () {
    return $this->priv;
};
$g6 = \Closure::bind($g5, null, Base::class);
function outer(Base $b): void
{
    $f = function () use ($b): void {
        echo $b->priv;
    };
    $f();
    $h = function () use ($b): void {
        echo $b->priv;
    };
    \Closure::bind($h, null, Base::class)();
    (function () {
        echo $this->priv;
    })->call($b);
    $k = (fn() => $this->priv)->bindTo($b, Base::class);
}
/** @param-closure-this Base $c */
function ct(\Closure $c): void
{
}
ct(function () {
    echo $this->priv;
});
class InB
{
    private int $own = 1;
    public function m(Base $b): void
    {
        ct(function () {
            echo $this->priv;
        });
        $me = $this;
        ct(function () use ($me) {
            echo $me->own;
            echo $this->priv;
        });
        (function () use ($me) {
            echo $me->own;
            echo $this->priv;
        })->call($b);
        (fn() => $this->priv)->call($b);
        (fn() => $this->priv)->bindTo($b, Base::class);
        $f = \Closure::bind(function () use ($me) {
            echo $me->own;
            echo self::class;
            echo $this->priv;
        }, $b, Base::class);
        echo $this->own;
    }
}
(function () {
    echo $this->priv;
})->call(new Base(1));
(function () {
    echo $this->priv;
})->bindTo(new Base(1));
