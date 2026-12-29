<?php

namespace Laws;

interface Named {}

interface Sized {}

abstract class Animal implements Named {}

final class Cat extends Animal implements Sized {}

class Dog extends Animal {}

class Puppy extends Dog implements Sized {}

final class Lone {}

class Open {}

/** @implements \IteratorAggregate<int, Lone> */
class Bag implements \IteratorAggregate
{
    public function getIterator(): \Iterator
    {
        return new \ArrayIterator([]);
    }
}

enum Suit
{
    case Hearts;
    case Spades;
    case Clubs;
}

enum Level: int implements Named
{
    case Low = 1;
    case High = 2;
}

/**
 * @phpstan-type Tree int|array<string, Tree>
 * @phpstan-type Chain null|array{0: int, 1: Chain}
 *
 * @template T
 * @template S of int|string
 * @template O of Animal
 * @template L of list<int>
 */
interface Types
{
    /**
     * @param mixed $mixed
     * @param null $null
     * @param bool $bool
     * @param true $true
     * @param false $false
     * @param int $int
     * @param 0 $zero
     * @param 1 $one
     * @param 1|2|3 $few
     * @param positive-int $positive
     * @param int<-2, 2> $around
     * @param int<min, 0> $atMostZero
     * @param int<2, 10> $upTo
     * @param float $float
     * @param 1.5 $oneAndHalf
     * @param 0.0 $zeroFloat
     * @param string $string
     * @param '' $empty
     * @param '0' $zeroText
     * @param 'a' $a
     * @param 'a'|'b'|'1' $texts
     * @param non-empty-string $nonEmpty
     * @param non-falsy-string $nonFalsy
     * @param numeric-string $numericText
     * @param lowercase-string $lower
     * @param uppercase-string $upper
     * @param non-empty-lowercase-string $nonEmptyLower
     * @param scalar $scalar
     * @param numeric $numeric
     * @param array-key $key
     * @param class-string $class
     * @param class-string<Animal> $animalClass
     * @param int|string|null $orNull
     * @param int|false $orFalse
     */
    public function scalars($mixed, $null, $bool, $true, $false, $int, $zero, $one, $few, $positive, $around, $atMostZero, $upTo, $float, $oneAndHalf, $zeroFloat, $string, $empty, $zeroText, $a, $texts, $nonEmpty, $nonFalsy, $numericText, $lower, $upper, $nonEmptyLower, $scalar, $numeric, $key, $class, $animalClass, $orNull, $orFalse): void;

    /**
     * @param array<mixed> $array
     * @param array{} $emptyShape
     * @param non-empty-array<mixed> $nonEmpty
     * @param array<int, int> $ints
     * @param array<string, int> $byName
     * @param array<string, int|null> $byNameOrNull
     * @param non-empty-array<string, string> $texts
     * @param array<'a'|'b', int> $fewKeys
     * @param array<int<0, 2>, bool> $rangeKeys
     * @param list<int> $list
     * @param list<mixed> $anyList
     * @param non-empty-list<int|string> $nonEmptyList
     * @param list<list<int>> $lists
     * @param array{a: int} $a
     * @param array{a: int, b?: string} $orB
     * @param array{a?: int, b?: string} $orBoth
     * @param array{a: int, ...} $open
     * @param array{a: 1, b: 'a'} $literals
     * @param array{a?: 1|2, ...<string, int>} $rest
     * @param array{int, string} $pair
     * @param list{int, 1?: int} $shortList
     * @param array{0: int, 2: int} $gap
     * @param array{a: array{b: int|null}} $nested
     * @param array{type: 'x', x: int}|array{type: 'y', y: string} $tagged
     * @param iterable<int, int> $iterable
     * @param array<int, int>|int $orInt
     * @param array<string, array{a: int}> $shapes
     */
    public function arrays($array, $emptyShape, $nonEmpty, $ints, $byName, $byNameOrNull, $texts, $fewKeys, $rangeKeys, $list, $anyList, $nonEmptyList, $lists, $a, $orB, $orBoth, $open, $literals, $rest, $pair, $shortList, $gap, $nested, $tagged, $iterable, $orInt, $shapes): void;

    /**
     * @param object $object
     * @param Animal $animal
     * @param Cat $cat
     * @param Dog $dog
     * @param Puppy $puppy
     * @param Named $named
     * @param Sized $sized
     * @param Named&Sized $both
     * @param Dog&Sized $sizedDog
     * @param Open&Sized $sizedOpen
     * @param Lone $lone
     * @param Cat|Dog $catOrDog
     * @param Lone|null $loneOrNull
     * @param Suit $suit
     * @param Suit::Hearts $hearts
     * @param Suit::Hearts|Suit::Spades $twoSuits
     * @param Level $level
     * @param Level::Low $low
     * @param \Traversable<int, int> $traversable
     * @param \UnitEnum $enum
     */
    public function objects($object, $animal, $cat, $dog, $puppy, $named, $sized, $both, $sizedDog, $sizedOpen, $lone, $catOrDog, $loneOrNull, $suit, $hearts, $twoSuits, $level, $low, $traversable, $enum): void;

    /**
     * @param T $any
     * @param S $key
     * @param O $animal
     * @param L $list
     * @param S&string $textKey
     * @param O&Sized $sized
     * @param T|null $orNull
     * @param array<S, T> $array
     * @param list<S> $keys
     * @param array{a: S} $shape
     * @param Tree $tree
     * @param Chain $chain
     * @param array<string, Tree> $trees
     */
    public function bound($any, $key, $animal, $list, $textKey, $sized, $orNull, $array, $keys, $shape, $tree, $chain, $trees): void;

    /**
     * @param int<0, max>|'a'|null $rangeOrText
     * @param float|int $number
     * @param '1'|1|1.0|true $ones
     * @param array<int|'x', mixed> $intsOrX
     * @param array{0?: int, 1?: int} $maybePair
     * @param non-empty-array{a?: int, b?: string} $someOf
     * @param non-empty-array<int|string, int> $counts
     * @param array{a: int}|list<int> $shapeOrList
     * @param array{a: int|string, b: bool}|array{a: null} $byNull
     * @param (Animal&Sized)|Lone $sizedOrLone
     * @param Suit::Clubs|Level $someCases
     * @param iterable<string, mixed> $byText
     * @param T&Animal $boundAnimal
     * @param array<class-string, int> $byClass
     * @param array<numeric-string|int, bool> $byNumber
     * @param array{a: Tree, ...<int, int>} $openTree
     * @param list{0: S, 1: T} $boundPair
     */
    public function joined($rangeOrText, $number, $ones, $intsOrX, $maybePair, $someOf, $counts, $shapeOrList, $byNull, $sizedOrLone, $someCases, $byText, $boundAnimal, $byClass, $byNumber, $openTree, $boundPair): void;
}
