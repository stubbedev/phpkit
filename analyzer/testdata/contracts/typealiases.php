<?php

namespace TypeAliases;

class Taken
{
}

interface TakenInterface
{
}

trait TakenTrait
{
}

enum TakenEnum
{
}

/**
 * @template T of \Countable
 * @phpstan-type Exported array{a: int}
 * @phpstan-type Taken array{a: int}
 * @phpstan-type Generic list<T>
 * @phpstan-type int string
 * @phpstan-type T string
 */
class Exports
{
}

/**
 * @phpstan-import-type Exported from Exports
 * @phpstan-import-type Exported from Exports as Taken
 * @phpstan-import-type Exported from Exports as TakenInterface
 * @phpstan-import-type Exported from Exports as TakenTrait
 * @phpstan-import-type Exported from Exports as TakenEnum
 * @phpstan-import-type Exported from Exports as string
 * @phpstan-import-type Exported from Exports as self
 * @phpstan-import-type Generic from Exports
 * @phpstan-type Exported array{b: int}
 * @phpstan-type self array{b: int}
 * @phpstan-type parent array{b: int}
 * @phpstan-type static array{b: int}
 * @phpstan-type mixed array{b: int}
 * @phpstan-type Closure array{b: int}
 * @phpstan-type stdClass array{b: int}
 * @phpstan-type Fine array{b: int}
 * @phpstan-type Unresolvable int&string
 * @phpstan-type Unresolvable2 array{a: int&string}
 * @phpstan-type Bad int<5, 1>
 * @phpstan-type Bad2 key-of<int>
 * @phpstan-type Bad3 value-of<int>
 * @phpstan-type Bad4 array{a: 1}['b']
 * @phpstan-type Bad5 Fine::FOO
 * @phpstan-type Bad6 array<int, int, int>
 * @phpstan-type Bad7 int-mask<string>
 */
class Imports
{
    /** @var Fine */
    public array $fine = ['b' => 1];
}

/**
 * @template T
 * @phpstan-type Pair<T> array{T, T}
 * @phpstan-type Pair2<U> array{U, U}
 */
class Shadowing
{
}

/**
 * @template T
 */
class InMethod
{
    /**
     * @template U
     * @phpstan-type U array{a: int}
     * @phpstan-type T array{a: int}
     * @phpstan-type Taken array{a: int}
     * @phpstan-type string array{a: int}
     * @phpstan-type Unresolvable int&string
     * @phpstan-type Pair<U> array{U, U}
     * @phpstan-import-type Exported from Exports as Taken
     * @phpstan-import-type Exported from Exports as U
     * @phpstan-import-type Missing from Exports
     * @phpstan-import-type Generic from Exports
     */
    public function method(): void
    {
    }
}

/**
 * @template U
 * @phpstan-type U array{a: int}
 * @phpstan-type Taken array{a: int}
 * @phpstan-type string array{a: int}
 * @phpstan-type Unresolvable int&string
 * @phpstan-type Missing2 NoSuchClass
 * @phpstan-type TraitAlias TakenTrait
 * @phpstan-import-type Exported from Exports as Taken
 */
function inFunction(): void
{
}

/**
 * @template TItem of \Countable
 * @template TOther
 * @phpstan-type Items list<TItem>
 * @phpstan-type Plain list<int>
 * @phpstan-type Own<TItem> list<TItem>
 */
class Collection
{
    /**
     * @phpstan-import-type Items from Collection
     */
    public function own(): void
    {
    }
}

/**
 * @phpstan-import-type Items from Collection
 */
class ImportsItems
{
}

/**
 * @phpstan-import-type Plain from Collection
 */
class ImportsPlain
{
}

/**
 * @phpstan-import-type Own from Collection
 */
class ImportsOwn
{
}

/**
 * @phpstan-import-type Items from Collection
 */
function importsItems(): void
{
}

/**
 * @phpstan-type Keys key-of<int>
 */
class KeyOf
{
}

/**
 * @phpstan-type Keys value-of<int>
 */
class ValueOf
{
}

/**
 * @phpstan-type Keys array{a: 1}['b']
 */
class OffsetOf
{
}

/**
 * @phpstan-type Keys int-mask<string>
 */
class MaskOf
{
}

/**
 * @phpstan-type Keys never
 * @phpstan-type Pure pure-callable(int): int
 * @phpstan-type Both \Countable&\Traversable
 * @phpstan-type Closed \Closure&\Countable
 * @phpstan-type NonEmpty non-empty-string&numeric-string
 * @phpstan-type Range int<1, 5>
 */
class Fine
{
}

/**
 * @phpstan-type Keys array{a: never}
 */
class NestedNever
{
}

/**
 * @phpstan-type closure int
 */
class NamedClosure
{
}

/**
 * @phpstan-type object int
 */
class NamedObject
{
}

/**
 * @phpstan-type resource int
 */
class NamedResource
{
}

/**
 * @phpstan-type number int
 */
class NamedNumber
{
}

/**
 * @phpstan-type Alias = int
 */
class EqualsSign
{
}

/**
 * @phpstan-type Taken int
 */
trait AliasTrait
{
}

/** @phpstan-type Taken int */
interface AliasInterface
{
}

/** @phpstan-type Taken int */
enum AliasEnum
{
}
