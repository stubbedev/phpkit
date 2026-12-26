<?php

namespace Readings\Circles;

function even($n)
{
    return $n === 0 ? yes() : odd($n - 1);
}

function odd($n)
{
    return $n === 0 ? no() : even($n - 1);
}

function yes()
{
    return label('yes');
}

function no()
{
    return label('no');
}

function label($text)
{
    return 'is ' . $text;
}

function first($n)
{
    return $n > 0 ? second($n - 1) : yes();
}

function second($n)
{
    return $n > 0 ? third($n - 1) : no();
}

function third($n)
{
    return $n > 0 ? first($n - 1) : even($n);
}

final class Left
{
    private $made = 0;

    public function make($n)
    {
        $this->made++;
        return $n > 0 ? (new Right())->make($n - 1) : $this->made();
    }

    public function made()
    {
        return $this->made;
    }
}

final class Right
{
    private $made = 'none';

    public function make($n)
    {
        $this->made = 'some';
        return $n > 0 ? (new Left())->make($n - 1) : $this->made();
    }

    public function made()
    {
        return $this->made;
    }
}

function usesCircles()
{
    $even = even(3);
    $first = first(4);
    $left = (new Left())->make(3);
    $right = (new Right())->made();
    return [$even, $first, $left, $right];
}
