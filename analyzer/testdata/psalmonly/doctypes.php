<?php

namespace App\DocTypes;

/** @phpstan-type Known array{id: int} */
final class Types
{
    public const array MODES = ['a' => 1];
}

/**
 * @phpstan-import-type Known from Types
 * @phpstan-import-type Unknown from Types
 */
final class Imports
{
    /** @var self::MISSING */
    public $mode = 1;

    /**
     * @param Known $known
     * @param key-of<Types::MODES> $mode
     * @param key-of<Types::ABSENT> $absent
     * @return value-of<Types::ABSENT>
     */
    public function read(array $known, string $mode, string $absent): int
    {
        return $known['id'] + strlen($mode . $absent);
    }
}
