<?php

declare(strict_types=1);

namespace Fixtures\TypedLater;

final class Settings
{
    /** @var array<string, mixed> */
    private array $values = [];

    public function set(string $name, mixed $value): void
    {
        $this->values[$name] = $value;
    }

    public function leavesWhenTruthy(): bool
    {
        foreach ($this->values as $value) {
            if ($value) {
                return true;
            }
        }

        return false;
    }

    public function throwsWhenTruthy(string $name): int
    {
        $value = $this->values[$name] ?? null;
        if ($value) {
            throw new \LogicException($name);
        }

        return 0;
    }

    public function replacesTheFalsy(string $name): int
    {
        $value = $this->values[$name] ?? null;
        if (!$value) {
            $value = $this->values;
        }

        return $value === [] ? 0 : 1;
    }

    public function leavesWhenFalsy(string $name): int
    {
        $value = $this->values[$name] ?? null;
        if (!$value) {
            return 0;
        }

        return 1;
    }

    public function isText(string $name): string
    {
        $value = $this->values[$name] ?? null;
        if (!is_string($value)) {
            return '';
        }

        return $value;
    }

    public function isNull(string $name): int
    {
        $value = $this->values[$name] ?? null;
        if ($value !== null) {
            return 1;
        }

        return 0;
    }
}
