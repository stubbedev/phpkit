<?php

namespace Agreed\ReflectedSubclass;

class Shape
{
}

final class Finder
{
    /**
     * @param class-string $name
     * @return \ReflectionClass<Shape>|null
     */
    public function shape(string $name): ?\ReflectionClass
    {
        $class = new \ReflectionClass($name);
        if (!$class->isSubclassOf(Shape::class)) {
            return null;
        }
        return $class;
    }

    /**
     * @param class-string $name
     * @return \ReflectionClass<Shape>|null
     */
    public function any(string $name): ?\ReflectionClass
    {
        $class = new \ReflectionClass($name);
        if ($class->isSubclassOf(Shape::class)) {
            return null;
        }
        return $class;
    }
}
