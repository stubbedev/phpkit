<?php

namespace CastClassNames;

interface Wrapper
{
}

class Texted implements Wrapper
{
    /** @return non-empty-string */
    public function __toString(): string
    {
        return 'x';
    }
}

class Plain implements Wrapper
{
}

/**
 * @param list<class-string<Wrapper>> $all
 * @param class-string<Wrapper> $name
 */
function registered(array $all, string $name): bool
{
    return in_array((string) $name, $all, true);
}

/** @param class-string<Texted> $name */
function made(string $name): Texted
{
    $cast = (string) $name;
    if ($cast === Texted::class) {
        echo 'the class itself';
    }
    if ($cast === Plain::class) {
        echo 'never';
    }
    return new $cast();
}

/** @param class-string<Texted>|Texted $either */
function named(string|Texted $either): bool
{
    return (string) $either === '';
}
