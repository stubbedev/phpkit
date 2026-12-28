<?php

namespace Undeclared\Receivers;

abstract class Shape
{
    private $kind = 'shape';

    public function label()
    {
        return $this->name();
    }

    public function described()
    {
        return ['label' => $this->label(), 'size' => $this->size(), 'kind' => $this->kind];
    }

    final public function tag()
    {
        return $this->mark();
    }

    public function itself()
    {
        return $this;
    }

    public function counted($n)
    {
        return $n > 0 ? $this->counted($n - 1) : $this->size();
    }

    public function with($v)
    {
        return ['label' => $this->label(), 'with' => $v];
    }

    public function within($v, $n)
    {
        return $n > 0 ? $this->within([$v], $n - 1) : [$this->name(), $v];
    }

    public function later($v)
    {
        return function () use ($v) {
            return [$this->badge(), $v];
        };
    }

    public function rekinded()
    {
        $this->kind = 'again';
        $this->mark();
        $this->name();

        return [$this->kind, $this->mark(), $this->name(), (fn () => $this->kind)(), $this->{'kind'}];
    }

    public function badge()
    {
        return $this->label();
    }

    protected function size()
    {
        return 1;
    }

    private function mark()
    {
        return 'mark';
    }

    abstract protected function name();
}

final class Circle extends Shape
{
    protected function name()
    {
        return 'circle';
    }

    public function own()
    {
        return $this->label();
    }
}

class Square extends Shape
{
    protected function name()
    {
        return 4;
    }

    protected function size()
    {
        return 2.5;
    }

    public function label()
    {
        return [parent::label()];
    }

    public function self()
    {
        return $this->label();
    }
}

final class Hiding extends Shape
{
    public $kind = 7;

    protected function name()
    {
        $this->kind = 8;

        return 'hiding';
    }

    public function mark()
    {
        return 1.5;
    }
}

if (PHP_VERSION_ID > 1) {
    class Twice extends Shape
    {
        protected function name()
        {
            return null;
        }

        protected function size()
        {
            return 'large';
        }

        public function itself()
        {
            return 'twice';
        }
    }
} else {
    class Twice extends Shape
    {
        protected function name()
        {
            return 'twice';
        }
    }
}

final class Below extends Twice
{
}

abstract class Popular
{
    public function label()
    {
        return $this->name();
    }

    abstract protected function name();
}

final class Fan1 extends Popular { protected function name() { return 1; } }
final class Fan2 extends Popular { protected function name() { return 2; } }
final class Fan3 extends Popular { protected function name() { return 3; } }
final class Fan4 extends Popular { protected function name() { return 4; } }
final class Fan5 extends Popular { protected function name() { return 5; } }
final class Fan6 extends Popular { protected function name() { return 6; } }
final class Fan7 extends Popular { protected function name() { return 7; } }
final class Fan8 extends Popular { protected function name() { return 8; } }
final class Fan9 extends Popular { protected function name() { return 9; } }
final class Fan10 extends Popular { protected function name() { return 10; } }
final class Fan11 extends Popular { protected function name() { return 11; } }
final class Fan12 extends Popular { protected function name() { return 12; } }
final class Fan13 extends Popular { protected function name() { return 13; } }
final class Fan14 extends Popular { protected function name() { return 14; } }
final class Fan15 extends Popular { protected function name() { return 15; } }
final class Fan16 extends Popular { protected function name() { return 16; } }
final class Fan17 extends Popular { protected function name() { return 17; } }

function usesReceivers()
{
    $label = (new Circle())->label();
    $described = (new Circle())->described();
    $own = (new Circle())->own();
    $tag = (new Circle())->tag();
    $itself = (new Circle())->itself();
    $counted = (new Circle())->counted(3);
    $square = (new Square())->label();
    $self = (new Square())->self();
    $size = (new Square())->described();
    $squares = (new Square())->counted(3);
    $hidden = (new Hiding())->described();
    $mark = (new Hiding())->tag();
    $rekinded = (new Hiding())->rekinded();
    $ownKind = (new Hiding())->kind;
    $inherited = (new Hiding())->label();
    $twice = (new Below())->label();
    $sized = (new Below())->counted(1);
    $twiceItself = (new Below())->itself();
    $fan = (new Fan1())->label();
    $with = (new Circle())->with(1.5);
    $withSquare = (new Square())->with(new Circle());
    $within = (new Circle())->within(1.5, 2);
    $later = (new Circle())->later(1.5)();
}

function takesReceivers(Circle $circle, Square $square, Shape $shape)
{
    $final = $circle->label();
    $open = $square->label();
    $abstract = $shape->label();
}
