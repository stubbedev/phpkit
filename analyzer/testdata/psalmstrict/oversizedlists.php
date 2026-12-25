<?php

namespace PsalmStrict\OversizedLists;

final class Table
{
    /** @var callable[] */
    private array $callbacks;

    /** @var array<callable|null> */
    private array $optional;

    public function __construct()
    {
        $this->callbacks = [
            null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null,
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null,
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null,
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
        ];
        $this->optional = [
            null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null,
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null,
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null,
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', 'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
            'strlen', null, 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen', 'strlen',
        ];
    }

    /** @return array<callable|null> */
    public function all(): array
    {
        return $this->callbacks + $this->optional;
    }
}
