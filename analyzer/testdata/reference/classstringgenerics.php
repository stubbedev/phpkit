<?php

namespace ClassStringGenerics;

/** @template T */
class Box
{
}

/** @template T of object = \stdClass */
class Defaulted
{
}

final class Constants
{
    /** @var class-string<\ArrayObject> */
    public const BUILTIN = \ArrayObject::class;
    /** @var class-string<Box> */
    public const OWN = Box::class;
    /** @var list<class-string<Box>> */
    public const LISTED = [Box::class];
    /** @var array<class-string<Box>, int> */
    public const KEYED = [Box::class => 1];
    /** @var class-string<\Traversable> */
    public const VALUELESS = \ArrayIterator::class;
    /** @var class-string<Defaulted> */
    public const DEFAULTED = Defaulted::class;
    /** @var class-string */
    public const ANY = Box::class;
    /** @var class-string<\Closure> */
    public const CLOSURE = \Closure::class;
    /** @var class-string<\Closure|\Countable> */
    public const EITHER = \Closure::class;
    /** @var class-string<int> */
    public const NUMBER = Box::class;
    /** @var class-string<callable> */
    public const CALLED = Box::class;
}

final class Members
{
    /** @var array<int, class-string<Box>> */
    public array $boxes = [];

    /**
     * @param class-string<Box> $bare
     * @param class-string<Box<int>> $full
     * @param object{a: Box, b: class-string<\ArrayObject>} $shaped
     * @return class-string<Box>
     */
    public function kinds(string $bare, string $full, object $shaped): string
    {
        return $shaped->b === $bare ? $full : $bare;
    }
}
