<?php

namespace ExcludedAssertions;

abstract class Atomic
{
    public function isObjectType(): bool
    {
        return true;
    }
}

class NamedObject extends Atomic
{
}

final class CallableObject extends Atomic
{
}

final class ObjectWithProperties extends Atomic
{
}

final class Callable_ extends Atomic
{
}

final class Reconciler
{
    /**
     * @psalm-assert-if-true CallableObject|ObjectWithProperties|NamedObject $type
     */
    private static function allowed(Atomic $type): bool
    {
        return $type instanceof ObjectWithProperties || $type instanceof CallableObject || $type instanceof NamedObject;
    }

    /** @param list<Atomic> $types */
    public static function decided(array $types, bool $intersectable): int
    {
        $n = 0;
        foreach ($types as $type) {
            if ($intersectable && self::allowed($type)) {
                $n++;
            } elseif ($type instanceof Callable_) {
                $n += 2;
            } elseif ($type->isObjectType()) {
                if ($intersectable && !self::allowed($type)) {
                    $n += 3;
                }
            }
        }
        return $n;
    }

    /** @param list<Atomic> $types */
    public static function undecided(array $types, bool $intersectable): int
    {
        $n = 0;
        foreach ($types as $type) {
            if ($intersectable && self::allowed($type)) {
                $n++;
            } elseif ($type->isObjectType()) {
                if (!self::allowed($type)) {
                    $n += 3;
                }
            }
        }
        return $n;
    }

    public static function single(Atomic $type): int
    {
        if (self::allowed($type)) {
            return 1;
        }
        return $type instanceof NamedObject ? 2 : 3;
    }
}
