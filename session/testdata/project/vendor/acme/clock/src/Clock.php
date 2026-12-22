<?php

namespace Acme\Clock;

final class Clock
{
    public function now(): int
    {
        return 'never';
    }

    public function zone(): string
    {
        return 'UTC';
    }
}
