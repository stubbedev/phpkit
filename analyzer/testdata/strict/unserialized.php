<?php

declare(strict_types=1);

namespace Unserialized;

final class Amount
{
    public function __construct(public readonly int $value)
    {
    }

    /** @param array{value: int} $data */
    public function __unserialize(array $data): void
    {
        $this->value = $data['value'];
    }

    public function change(): void
    {
        $this->value = 1;
    }
}
