<?php

final class Transitions
{
    /** @var list<array<string, bool|int|string>>|null */
    private ?array $transitions = null;

    public function read(DateTimeZone $zone): void
    {
        $this->transitions = $zone->getTransitions(0, 1);
    }

    public function known(): bool
    {
        return $this->transitions !== null;
    }
}

