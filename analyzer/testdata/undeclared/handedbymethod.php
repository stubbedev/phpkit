<?php

namespace Undeclared\HandedByMethod;

final class Holder
{
    public static int|string|null $shared = null;
    public int|string|null $held = null;
    public int $count = 0;

    public function &held(): int|string|null
    {
        return $this->held;
    }

    public static function &shared(): int|string|null
    {
        return self::$shared;
    }

    public function fill(): void
    {
        $this->held = 7;
    }
}

function writtenThroughIt()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held();
    $held = 'a';
    $result = [$held, $holder->held];

    return $result;
}

function writtenBeneathIt()
{
    $holder = new Holder();
    $held = &$holder->held();
    $held = 'a';
    $holder->held = 3;
    $result = [$held, $holder->held];

    return $result;
}

function writtenByMethod()
{
    $holder = new Holder();
    $held = &$holder->held();
    $held = 'a';
    $holder->fill();
    $result = $held;

    return $result;
}

function countedUp()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = &$holder->held();
    $held++;
    $result = $holder->held;

    return $result;
}

function ofStatic()
{
    Holder::$shared = 1;
    $shared = &Holder::shared();
    $shared = 'a';
    $first = Holder::$shared;
    Holder::$shared = 5;
    $result = [$shared, $first];

    return $result;
}

function inOneBranch(bool $refer)
{
    $holder = new Holder();
    $holder->held = 1;
    if ($refer) {
        $held = &$holder->held();
    } else {
        $held = 7;
    }
    $held = 'a';
    $result = $holder->held;

    return $result;
}

function givenUp()
{
    $holder = new Holder();
    $held = &$holder->held();
    unset($held);
    $held = 5;
    $holder->held = 'a';
    $result = [$held, $holder->held];

    return $result;
}

function valueOnly()
{
    $holder = new Holder();
    $holder->held = 1;
    $held = $holder->held();
    $held = 'a';
    $result = [$held, $holder->held];

    return $result;
}
