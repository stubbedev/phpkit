<?php

final class AnnotatedParameters
{
    private static array $annotated = [];

    /** @return list<string> */
    public static function deprecations(string $class, string $method): array
    {
        $deprecations = $defined = [];
        if (isset(self::$annotated[$class][$method])) {
            foreach (self::$annotated[$class][$method] as $name => $deprecation) {
                if (!isset($defined[$name])) {
                    $deprecations[] = $class;
                }
            }
        }

        return $deprecations;
    }

    public static function annotate(string $class, string $method, mixed $annotation): void
    {
        self::$annotated[$class][$method] = $annotation;
    }
}
