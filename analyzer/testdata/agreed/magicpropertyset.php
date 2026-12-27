<?php

namespace Agreed\MagicPropertySet;

/**
 * @property-read string $read
 * @property string $both
 */
final class Magic
{
    public string $declared = 'a';

    public function __get(string $name): string
    {
        return $name;
    }

    public function __isset(string $name): bool
    {
        return false;
    }

    public function read(): ?string
    {
        return $this->read ?? null;
    }

    public function both(): ?string
    {
        return $this->both ?? null;
    }

    public function isRead(): bool
    {
        return isset($this->read);
    }

    public function declared(): string
    {
        return $this->declared ?? 'b';
    }
}
