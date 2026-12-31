<?php

namespace E;

/**
 * @phpstan-type Point array{x: int, y: int}
 * @phpstan-type Points list<Point>
 * @phpstan-type Pair<T, U = string> array{first: T, second: U}
 * @psalm-type Bounded<T of int> list<T>
 * @phpstan-type Selection array<string, true|Selection>
 * @phpstan-type Tree<T> array{value: T, children: list<Tree<T>>}
 * @phpstan-type Loop int|Loop
 * @phpstan-type Spiral<T> T|Spiral<T>
 * @phpstan-type Forest list<Branch>
 * @phpstan-type Branch array{leaf: int}|Forest
 */
class Shapes
{
    const STATUS_ON = 1;
    const STATUS_OFF = 0;
    const NAME = 'shapes';
    const NAMES = ['a' => 1, 'b' => 2];
    const LIMIT = self::STATUS_ON;
    const UNQUALIFIED = GLOBAL_LIMIT;
    const QUALIFIED = \E\GLOBAL_LIMIT;
    const KEY = 'name';
    const INDEX = '7';
    const OWN = self::class;

    /** @return Point */
    public function point() {}

    /** @return Points */
    public function points() {}

    /** @return array{self::OWN: int} */
    public function keyedByClass() {}

    /** @return self::STATUS_* */
    public function status() {}

    /** @return key-of<self::NAMES> */
    public function keys() {}

    /** @return value-of<self::NAMES> */
    public function values() {}

    /** @return self::LIMIT */
    public function limit() {}

    /** @return self::UNQUALIFIED */
    public function unqualified() {}

    /** @return self::QUALIFIED */
    public function qualified() {}

    /** @return Suit::Hearts|Suit::* */
    public function suit() {}

    /** @return value-of<Suit> */
    public function suitValue() {}

    /** @return key-of<list<string>> */
    public function listKeys() {}

    /** @return Missing::X */
    public function missing() {}

    /** @return Pair<int, bool> */
    public function pair() {}

    /** @return Pair<int> */
    public function pairDefault() {}

    /** @return Bounded */
    public function bounded() {}

    /** @return list<Pair<Point, Bounded<positive-int>>> */
    public function nested() {}

    /** @return Selection */
    public function selection() {}

    /** @return Tree<int> */
    public function tree() {}

    /** @return Loop */
    public function loop() {}

    /** @return Spiral<int> */
    public function spiral() {}

    /** @return Forest */
    public function forest() {}

    /** @return array{self::KEY: string, self::INDEX?: int, self::STATUS_ON: bool, Suit::Hearts: int, Missing::X: float} */
    public function keyed() {}
}

/**
 * @phpstan-import-type Point from Shapes as Spot
 * @phpstan-import-type Pair from Shapes
 */
class User
{
    /** @return Spot|null */
    public function at() {}

    /** @return Pair<float, Spot> */
    public function pair() {}
}

enum Suit: string
{
    case Hearts = 'H';
    case Spades = 'S';
}

/**
 * @phpstan-type Keyed<K, V = null> (V is null ? list<K> : array<K, V>)
 * @phpstan-type Other<K> (K is not int ? string : float)
 */
class Decided
{
    /** @return Keyed<int> */
    public function one() {}

    /** @return Keyed<string, int> */
    public function two() {}

    /** @return Keyed<string, int|null> */
    public function either() {}

    /** @return Other<int> */
    public function met() {}

    /** @return Other<string> */
    public function unmet() {}

    /**
     * @template T
     * @return Other<T>
     */
    public function open() {}
}
