<?php

namespace Issues\UnstatedValues;

use ArrayIterator;
use Countable;
use Exception;
use Generator;
use Iterator;
use IteratorAggregate;
use Traversable;

interface Rows extends IteratorAggregate
{
    public function rows(): int;
}

interface TypedRows extends IteratorAggregate
{
    public function getIterator(): Generator;
}

interface PlainRows extends IteratorAggregate
{
    public function getIterator(): Traversable;
}

interface DescribedRows extends IteratorAggregate
{
    /** @return Traversable<int, string> */
    public function getIterator(): Traversable;
}

interface Steps extends Iterator
{
}

interface Cursor extends Traversable
{
}

class Listed extends ArrayIterator
{
}

abstract class OverRows implements IteratorAggregate
{
    public function getIterator(): Rows
    {
        throw new Exception;
    }
}

abstract class OverTypedRows implements IteratorAggregate
{
    public function getIterator(): TypedRows
    {
        throw new Exception;
    }
}

abstract class OverPlainRows implements IteratorAggregate
{
    public function getIterator(): PlainRows
    {
        throw new Exception;
    }
}

abstract class OverDescribedRows implements IteratorAggregate
{
    public function getIterator(): DescribedRows
    {
        throw new Exception;
    }
}

abstract class OverSteps implements IteratorAggregate
{
    public function getIterator(): Steps
    {
        throw new Exception;
    }
}

abstract class OverCursor implements IteratorAggregate
{
    public function getIterator(): Cursor
    {
        throw new Exception;
    }
}

abstract class OverListed implements IteratorAggregate
{
    public function getIterator(): Listed
    {
        throw new Exception;
    }
}

abstract class OverNullable implements IteratorAggregate
{
    public function getIterator(): ?Listed
    {
        throw new Exception;
    }
}

abstract class OverIterator implements IteratorAggregate
{
    public function getIterator(): Iterator
    {
        throw new Exception;
    }
}

abstract class OverEither implements IteratorAggregate
{
    public function getIterator(): Listed|Steps
    {
        throw new Exception;
    }
}

abstract class OverTraversable implements IteratorAggregate
{
    public function getIterator(): Traversable
    {
        throw new Exception;
    }
}

abstract class Undecided implements IteratorAggregate
{
}

abstract class Inheriting extends OverRows
{
}

/** @implements IteratorAggregate<int, string> */
abstract class Described implements IteratorAggregate
{
    public function getIterator(): Rows
    {
        throw new Exception;
    }
}

abstract class Integers implements Iterator
{
    public function current(): int
    {
        return 1;
    }
}

abstract class OverNullableTraversable implements IteratorAggregate
{
    public function getIterator(): ?Traversable
    {
        throw new Exception;
    }
}

abstract class OverCountable implements IteratorAggregate
{
    public function getIterator(): Traversable&Countable
    {
        throw new Exception;
    }
}

abstract class OverGenerator implements IteratorAggregate
{
    public function getIterator(): Generator
    {
        yield 1;
    }
}

abstract class OverNullableRows implements IteratorAggregate
{
    public function getIterator(): ?Rows
    {
        throw new Exception;
    }
}

abstract class OverArrayIterator implements IteratorAggregate
{
    public function getIterator(): ArrayIterator
    {
        throw new Exception;
    }
}

abstract class OverIntegers implements IteratorAggregate
{
    public function getIterator(): Integers
    {
        throw new Exception;
    }
}

function withRows(Rows $x): void
{
}

function withTypedRows(TypedRows $x): void
{
}

function withPlainRows(PlainRows $x): void
{
}

function withDescribedRows(DescribedRows $x): void
{
}

function withSteps(Steps $x): void
{
}

function withCursor(Cursor $x): void
{
}

function withListed(Listed $x): void
{
}

function withOverRows(OverRows $x): void
{
}

function withOverTypedRows(OverTypedRows $x): void
{
}

function withOverPlainRows(OverPlainRows $x): void
{
}

function withOverDescribedRows(OverDescribedRows $x): void
{
}

function withOverSteps(OverSteps $x): void
{
}

function withOverCursor(OverCursor $x): void
{
}

function withOverListed(OverListed $x): void
{
}

function withOverNullable(OverNullable $x): void
{
}

function withOverIterator(OverIterator $x): void
{
}

function withOverEither(OverEither $x): void
{
}

function withOverTraversable(OverTraversable $x): void
{
}

function withUndecided(Undecided $x): void
{
}

function withInheriting(Inheriting $x): void
{
}

function withDescribed(Described $x): void
{
}

function withIntegers(Integers $x): void
{
}

function withOverNullableTraversable(OverNullableTraversable $x): void
{
}

function withOverCountable(OverCountable $x): void
{
}

function withOverGenerator(OverGenerator $x): void
{
}

function withOverNullableRows(OverNullableRows $x): void
{
}

function withOverArrayIterator(OverArrayIterator $x): void
{
}

function withOverIntegers(OverIntegers $x): void
{
}
