<?php

namespace VarTagNativeConstants;

enum Suit
{
    case Hearts;
}

class Limits
{
    public const COUNT = 1;
    /** @var int<0, 5> */
    public const DOCUMENTED = 1;
    public const int TYPED = 1;
    public const LIST = [1, 2];
    public const ALIAS = self::COUNT;

    public function own(): void
    {
        /** @var string $fromSelf */
        $fromSelf = self::COUNT;
        /** @var string $fromStatic */
        $fromStatic = static::COUNT;
        echo $fromSelf, $fromStatic;
    }
}

final class Child extends Limits
{
    public function inherited(): void
    {
        /** @var string $fromParent */
        $fromParent = parent::COUNT;
        echo $fromParent;
    }
}

function fetched(): void
{
    /** @var string $count */
    $count = Limits::COUNT;
    /** @var int $fits */
    $fits = Limits::COUNT;
    /** @var string $documented */
    $documented = Limits::DOCUMENTED;
    /** @var int<2, 3> $range */
    $range = Limits::DOCUMENTED;
    /** @var string $typed */
    $typed = Limits::TYPED;
    /** @var string $alias */
    $alias = Limits::ALIAS;
    /** @var string $case */
    $case = Suit::Hearts;
    /** @var Suit $suit */
    $suit = Suit::Hearts;
    /** @var string $name */
    $name = Limits::class;
    /** @var int $wrongName */
    $wrongName = Limits::class;
    echo $count, $fits, $documented, $range, $typed, $alias, $name, $wrongName;
    var_dump($case, $suit, Limits::LIST);
}
