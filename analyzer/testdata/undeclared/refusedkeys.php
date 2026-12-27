<?php

namespace Undeclared\Keys;

class Normalizer
{
    protected function allows(object|string $class, string $attribute): bool
    {
        return $attribute !== $class;
    }

    protected function iterates(iterable|string $class): bool
    {
        return $class !== '';
    }
}

final class MethodNormalizer extends Normalizer
{
    private static $cache = [];

    protected function allows($classOrObject, string $attribute): bool
    {
        if (!parent::allows($classOrObject, $attribute)) {
            return false;
        }
        $class = is_object($classOrObject) ? $classOrObject::class : $classOrObject;
        if (!isset(self::$cache[$class])) {
            self::$cache[$class] = new \ReflectionClass($class);
        }
        $reflection = self::$cache[$class];

        return $reflection->hasMethod($attribute);
    }

    protected function iterates($class): bool
    {
        $iterates = parent::iterates($class);
        $given = $class;

        return $iterates && isset(self::$cache[$given]);
    }

    protected function named($class): bool
    {
        $allows = parent::allows($class, 'name');
        $given = $class;

        return $allows && isset(self::$cache[$given]);
    }
}

function refused(?array $rows): void
{
    $only = $rows ?? [];
    trim($only);
    $left = $only;
    echo $left;
}
