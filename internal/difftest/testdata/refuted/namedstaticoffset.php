<?php

final class NamedStaticOffset
{
    private static array $named = [];
    private static array $namedMethods = [];

    public static function holdsArrays(string $name, mixed $value): bool
    {
        self::${$name}['class'] = $value;
        self::${$name.'Methods'}['class']['method'] = [$value];
        self::${$name}['class'] = self::${$name}['class'] ? self::${$name.'Methods'}['class'] + (array) self::${$name}['class'] : self::${$name.'Methods'}['class'];

        return is_array(self::$named) && is_array(self::$namedMethods);
    }
}

return array_all([null, true, 0, 1.5, 'text', [], ['a' => 1], new \stdClass(), STDIN], static fn (mixed $value): bool => NamedStaticOffset::holdsArrays('named', $value));
