<?php
namespace ConditionalArguments;

use function PHPStan\dumpType;

enum Suit
{
    case Hearts;
}

/**
 * @template TKey of array-key
 * @template TValue
 */
interface Table
{
    /**
     * @template TGroup of array-key|\UnitEnum
     *
     * @param TGroup $group
     *
     * @return self<(TGroup is \UnitEnum ? array-key : TGroup), int>
     */
    public function named($group);

    /**
     * @template TGroup of array-key|\UnitEnum
     *
     * @param TGroup $group
     *
     * @return self<(TGroup is \UnitEnum ? TGroup : array-key), int>
     */
    public function swapped($group);

    /**
     * @template TGroup
     *
     * @param TGroup $group
     *
     * @return self<(TGroup is \UnitEnum ? int : TGroup), int>
     */
    public function unbounded($group);

    /**
     * @template TGroup
     *
     * @param TGroup $group
     *
     * @return self<(TGroup is string ? TGroup : int), int>
     */
    public function text($group);

    /**
     * @return self<($group is string ? string : float), int>
     */
    public function byParameter(mixed $group);
}

/**
 * @template T of array-key|\UnitEnum|\Stringable
 *
 * @param T $given
 *
 * @return (T is \UnitEnum ? 1 : (T is \Stringable ? 2 : T))
 */
function nested(mixed $given): mixed
{
    throw new \LogicException(gettype($given));
}

/**
 * @template T of array-key|\UnitEnum
 *
 * @param T $given
 *
 * @return (T is not \UnitEnum ? list<T> : 1)
 */
function negated(mixed $given): mixed
{
    throw new \LogicException(gettype($given));
}

/**
 * @template TKey of array-key
 *
 * @param array<TKey, int> $rows
 *
 * @return (TKey is int ? list<int> : array<TKey, int>)
 */
function keyed(array $rows): array
{
    return $rows;
}

/**
 * @return ($given is int ? 1 : 2)
 */
function every(int|string ...$given): int
{
    return count($given);
}

/**
 * @param array<int> $rows
 * @param array{a: 1, 5: 2} $shape
 */
function shown(int|Suit $either, Suit $suit, string $text, int $number, mixed $any, array $rows, array $shape): void
{
    dumpType(nested($either));
    dumpType(nested($suit));
    dumpType(nested($number));
    dumpType(nested($any));
    dumpType(negated($either));
    dumpType(negated($suit));
    dumpType(keyed($rows));
    dumpType(keyed($shape));
    dumpType(every($number, $number));
    dumpType(every($number, $text));
    dumpType(every($text, $text));
}
