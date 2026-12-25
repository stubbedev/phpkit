<?php

namespace DocumentedBranches;

interface Source
{
    public function get(string $key): mixed;
}

final class Reader
{
    /** @var array<string, int> */
    public $counts = [];

    /** @param string $name */
    public function throughEveryPath($name, Source $source): int
    {
        if (is_string($name)) {
            return 1;
        }
        $value = $source->get('a');

        return strlen($value);
    }

    /** @param string $name */
    public function inExcludedBranch($name, Source $source): void
    {
        if (!is_string($name)) {
            $value = $source->get('a');
            echo strlen($value);
        }
    }

    public function readBack(): void
    {
        if (is_string($this->counts)) {
            $this->counts = unserialize($this->counts);
        }
    }

    /** @param string $name */
    public function throughExcludedObject($name): string
    {
        if ($name instanceof \Exception) {
            $name = $name->xdebug;
        }

        return $name;
    }

    /** @param string $name */
    public function endsNowhere($name): int
    {
        if (is_string($name)) {
            return 1;
        }
    }
}
