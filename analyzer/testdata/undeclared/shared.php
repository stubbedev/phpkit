<?php

namespace Undeclared\Shared;

final class Lends
{
    public function lend()
    {
        return function ($value) {
            $this->borrowed = $value;
            $this->taken($value);
            return static::class;
        };
    }
}

final class Loops
{
    private $rows = [1];
    private $copy = [1];
    private $kept = [1];
    private $given = [1];
    private $nested = [1];

    public function keep()
    {
        $rows = [1, 2];
        foreach ($rows as &$row) {
            $row = 3;
        }
        $this->rows = $rows;
        $this->copy = $rows;
        return 1;
    }

    public function change()
    {
        $this->rows[1] = 'x';
        $this->copy[1] = 2.5;
        $rows = $this->rows;
        $copy = $this->copy;
    }

    public function hand()
    {
        $rows = [1, 2];
        foreach ($rows as &$row) {
            $row = 3;
        }
        $this->given = $rows;
        return $rows;
    }

    public function read()
    {
        $given = $this->given;
        $nested = $this->nested;
        $kept = $this->kept;
    }

    public function captured()
    {
        $rows = [1, 2];
        foreach ($rows as &$row) {
        }
        $this->kept = $rows;
        $later = function () use (&$row) {
            $row = 'later';
        };
        return $later;
    }

    public function nest(bool $flag)
    {
        $one = 1;
        $rows = [&$one];
        $this->nested = $flag ? ['in' => $rows] : [];
        return function () use (&$one) {
            $one = 'x';
        };
    }
}

final class Slots
{
    private $slot = [1];
    private $handed = [1];
    private $lent = [1];

    public function keep(Slots $other)
    {
        $values = [1, 2];
        $first = &$values[0];
        $this->slot = $values;
        $other->handed = $values;
        $other->take($values);
        $first = 'x';
    }

    private function take($values)
    {
        $values = $values;
        $this->lent = $values;
    }

    public function read()
    {
        $slot = $this->slot;
        $handed = $this->handed;
        $lent = $this->lent;
    }
}

abstract class Base
{
    public static function each($callback)
    {
        self::one(1);
        array_map($callback, ['x']);
    }

    private static function one($value)
    {
        $value = $value;
    }

    private function two($value)
    {
        $value = $value;
    }

    public function both($name)
    {
        $this->two(1);
        foreach ([$this] as $that) {
            call_user_func([$that, 'two'], 1.5);
        }
        call_user_func([$this, $name], 'x');
        call_user_func(array(static::class, 'one'), 'x');
    }

    public function pass()
    {
        self::each([$this, 'two']);
    }
}

final class Derived extends Base
{
}

function pair()
{
    $v = 1;
    return [&$v, &$v];
}

function last($rows)
{
    $rows = [1, 2];
    foreach ($rows as &$row) {
        $row = 3;
    }
    return $rows;
}

function cell()
{
    $a = [1, 2];
    $x = &$a[0];
    $f = [$a, function () use (&$x) {
        $x = 'x';
    }];
    return $f;
}

function givesPair()
{
    $pair = pair();
    $pair[0] = 'x';
    $read = $pair[1];
    $last = last(1);
    $cell = cell();
    $inner = $cell[0];
    $cell[1]();
    $inner = $cell[0];
}

function usesLoops()
{
    $loops = new Loops();
    $loops->keep();
    $loops->change();
    $loops->change();
    $rows = $loops->hand();
    $rows[1] = 'x';
    $loops->read();
    $later = $loops->captured();
    $later();
    $loops->read();
    $set = $loops->nest(true);
    $set();
    $loops->read();
    $slots = new Slots();
    $slots->keep(new Slots());
    $slots->read();
    $slots->keep($slots);
    $slots->read();
}

function usesBase()
{
    $derived = new Derived();
    $derived->both('two');
    $derived->pass();
    Base::each([$derived, 'two']);
    Base::each([Derived::class, 'one']);
}
