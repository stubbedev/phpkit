<?php

namespace SubclassOfItself;

interface Named
{
}

class Base implements Named
{
    public function own(): bool
    {
        return is_subclass_of($this, self::class);
    }
}

final class Child extends Base
{
    public function same(): bool
    {
        return is_subclass_of($this, self::class);
    }
}

enum Suit
{
    case Hearts;
}

/** @param class-string<Child> $child */
function decided(Child $object, Suit $suit, string $child): void
{
    if (is_subclass_of($object, Child::class)) {
        echo 'never';
    }
    if (is_subclass_of($object, Child::class, false)) {
        echo 'never';
    }
    if (is_subclass_of($suit, Suit::class)) {
        echo 'never';
    }
    if (is_subclass_of($child, Child::class)) {
        echo 'never';
    }
    if (is_subclass_of(new Base(), Base::class)) {
        echo 'never';
    }
    if (is_subclass_of(Child::class, Child::class)) {
        echo 'never';
    }
    if (is_subclass_of(Child::class, Base::class)) {
        echo 'always';
    }
    if (is_subclass_of($object, Named::class)) {
        echo 'always';
    }
}

/** @param class-string<Base> $base */
function undecided(Base $object, Named $named, Child|Base $either, string $base): void
{
    if (is_subclass_of($object, Base::class)) {
        echo 'a child';
    }
    if (is_subclass_of($named, Named::class)) {
        echo 'a class';
    }
    if (is_subclass_of($either, Child::class)) {
        echo 'another class';
    }
    if (is_subclass_of($base, Base::class)) {
        echo 'the name of a child';
    }
    if (is_subclass_of($object, $base)) {
        echo 'of a named class';
    }
}
