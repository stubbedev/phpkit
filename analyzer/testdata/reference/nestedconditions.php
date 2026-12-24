<?php

namespace NestedConditions;

class Atomic
{
}

class ListType extends Atomic
{
}

final class NonEmptyList extends ListType
{
}

final class Shape extends Atomic
{
}

final class Plain extends Atomic
{
}

final class Inferred
{
    public int $count = 0;

    /**
     * @return (
     *     $type is Shape ? self : (
     *         $type is NonEmptyList ? self : (
     *             $type is ListType ? self : null
     *         )
     *     )
     * )
     */
    public static function infer(Atomic $type): ?self
    {
        return $type instanceof ListType || $type instanceof Shape ? new self() : null;
    }

    /**
     * @return ($type is not Shape ? ($type is Plain ? null : self) : self)
     */
    public static function negated(Atomic $type): ?self
    {
        return $type instanceof Plain ? null : new self();
    }
}

/** @param ListType|Shape $known */
function known(Atomic $known, Atomic $any, ListType|Plain $mixed, Shape|ListType $other, bool $b): void
{
    \PHPStan\dumpType(Inferred::infer($known));
    \PHPStan\dumpType(Inferred::infer($any));
    \PHPStan\dumpType(Inferred::infer($mixed));
    \PHPStan\dumpType(Inferred::negated($other));
    \PHPStan\dumpType(Inferred::negated($mixed));
    if (($inferred = Inferred::infer($known)) && $inferred->count === 0 && $b) {
        return;
    }
    if (($inferred = Inferred::infer($any)) && $inferred->count === 0 && $b) {
        return;
    }
}
