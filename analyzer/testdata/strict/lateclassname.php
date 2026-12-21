<?php

declare(strict_types=1);

namespace LateClassName;

class Identifier
{
    public static function accepts(string $id): bool
    {
        if ($id === '' && in_array(static::class, [self::class, NilIdentifier::class], true)) {
            return true;
        }
        if (static::class === NilIdentifier::class) {
            return false;
        }

        return static::class === Unrelated::class;
    }
}

final class NilIdentifier extends Identifier
{
}

class Unrelated
{
}
