<?php

namespace NamedIsA;

class Base
{
}

class Child extends Base
{
}

final class Sealed
{
}

/**
 * @template T of Base
 * @param class-string $any
 * @param class-string<\Countable> $countable
 * @param class-string<Base> $base
 * @param class-string<T> $templated
 * @param T $made
 */
function undecided(object $object, \ArrayObject $list, Child $child, Base $made, string $any, string $countable, string $base, string $templated): void
{
    if (is_a($object, $any)) {
        echo 'any object';
    }
    if (is_a($list, $countable)) {
        echo 'an interface';
    }
    if (is_a($child, $base)) {
        echo 'a parent';
    }
    if (is_a($made, $templated)) {
        echo 'a template';
    }
    if (is_a($any, $any, true)) {
        echo 'two names';
    }
    if (is_a($base, $base, true)) {
        echo 'the same name';
    }
}

/** @param class-string $class */
function declaring(string $class, object $object): bool
{
    $name = (new \ReflectionMethod($class, 'run'))->getDeclaringClass()->name;

    return is_a($object, $name) || is_a($class, $name, true);
}

/** @param class-string<Base> $base */
function decided(Child $child, Sealed $sealed, string $base): void
{
    if (is_a($child, Base::class)) {
        echo 'always';
    }
    if (is_a($child, 'NamedIsA\Base')) {
        echo 'always';
    }
    if (is_a($base, Base::class, true)) {
        echo 'always';
    }
    if (is_a($sealed, $base)) {
        echo 'never';
    }
}

/** @param class-string<Base> $base */
function other(Child $child, string $base): string
{
    if (is_a($child, $base)) {
        return 'named';
    }
    return $child::class;
}
