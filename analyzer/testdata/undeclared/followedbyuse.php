<?php

declare(strict_types=1);

namespace Undeclared\FollowedByUse;

final class Go
{
    public string $name = 'go';

    public function go(): int
    {
        return 1;
    }

    public static function make(): self
    {
        return new self();
    }

    public function same($o)
    {
        return $o->go();
    }
}

final class Walk
{
    public ?int $name = null;

    public function go(): string
    {
        return 'walk';
    }
}

function ran($o)
{
    return $o->go();
}

function named($o)
{
    $name = $o->name;

    return $name;
}

function itemOf($a, $k = 'k')
{
    return $a['k'];
}

function madeOf($class)
{
    return new $class();
}

function madeBy($class)
{
    return $class::make();
}

function added($a, $b = 1)
{
    return $a + $b;
}

function each($all)
{
    $names = [];
    foreach ($all as $one) {
        $names[] = $one->go();
    }

    return $names;
}

function handing($o)
{
    return [ran($o)];
}

function deep($o)
{
    return handing($o);
}

function deeper($o)
{
    return deep($o);
}

function again($o, $n)
{
    return $n > 0 ? again($o, $n - 1) : $o->go();
}

function replaced($o)
{
    $o = new Walk();

    return $o->go();
}

function changed($o)
{
    $other = &$o;
    $other = new Walk();

    return $o->go();
}

function calls(Go|Walk $either, ?Go $maybe): array
{
    $int = ran(new Go());
    $string = ran(new Walk());
    $both = ran($either);
    $name = named(new Go());
    $empty = named(new Walk());
    $item = itemOf(['k' => 1.5]);
    $class = madeOf(Go::class);
    $written = madeOf('Undeclared\FollowedByUse\Walk');
    $made = madeBy(Go::class);
    $sum = added(1.5);
    $sums = added(1, 2);
    $names = each([new Go()]);
    $one = handing(new Go());
    $two = deep(new Go());
    $three = deeper(new Go());
    $rounds = again(new Go(), 3);
    $walk = replaced(new Go());
    $walks = changed(new Go());
    $method = (new Go())->same(new Walk());

    return [$int, $string, $both, $name, $empty, $item, $class, $written, $made, $sum, $sums, $names, $one, $two, $three, $rounds, $walk, $walks, $method];
}

function lastOf($o)
{
    static $last;
    $before = $last;
    $last = $o->go();

    return $before;
}

final class Keeping
{
    private $kept;

    public function keep($o)
    {
        $before = $this->kept;
        $this->kept = $o->go();

        return [$before, $this->kept];
    }
}

function tested($value)
{
    if (is_int($value)) {
        return $value + 1;
    }

    return is_string($value) ? strlen($value) : $value;
}

function heldIn($value)
{
    return ['held' => $value, 'twice' => $value . $value];
}

function keeps(Keeping $keeping, int|string $either): array
{
    $first = lastOf(new Go());
    $second = lastOf(new Walk());
    $kept = $keeping->keep(new Go());
    $after = $keeping->keep(new Walk());
    $int = tested(1);
    $length = tested('a');
    $float = tested(1.5);
    $held = heldIn($either)['held'];

    return [$first, $second, $kept, $after, $int, $length, $float, $held];
}
