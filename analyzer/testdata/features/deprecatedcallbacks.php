<?php

/** @deprecated */
function outdated(string $text): string
{
    return $text;
}

/** @param callable(string): string $called */
function handed(callable $called): string
{
    return $called('a');
}

final class Callbacks
{
    /** @deprecated */
    public static function still(string $text): string
    {
        return $text;
    }

    /** @deprecated */
    public function moving(string $text): string
    {
        return $text;
    }

    public function handed(callable $called, callable ...$more): string
    {
        return $called('a') . count($more);
    }

    /**
     * @param list<string> $texts
     * @return list<mixed>
     */
    public function named(array $texts, bool $either): array
    {
        $function = 'utf8_decode';
        $method = [self::class, 'still'];
        return [
            array_map('utf8_encode', $texts),
            array_map('\UTF8_encode', $texts),
            array_map($function, $texts),
            array_map(callback: 'outdated', array: $texts),
            array_map('Callbacks::still', $texts),
            array_map(['Callbacks', 'still'], $texts),
            array_map($method, $texts),
            array_map([$this, 'moving'], $texts),
            array_map(['Outdated', 'kept'], $texts),
            array_map([Outdated::class, 'kept'], $texts),
            array_map([new Outdated(), 'kept'], $texts),
            call_user_func('utf8_encode', 'a'),
            call_user_func_array('utf8_encode', ['a']),
            Closure::fromCallable('utf8_encode'),
            handed('utf8_encode'),
            $this->handed('trim', 'utf8_encode'),
            new CallbackFilterIterator(new ArrayIterator($texts), 'outdated'),
            $function('a'),
            $method('a'),

            array_map($either ? 'utf8_encode' : 'trim', $texts),
            is_callable('utf8_encode'),
            function_exists('utf8_encode'),
            array_map('trim', $texts),
            PHP_VERSION_ID < 80200 ? array_map('utf8_encode', $texts) : [],
        ];
    }
}

/** @deprecated */
final class Outdated
{
    public static function kept(string $text): string
    {
        return $text;
    }
}
