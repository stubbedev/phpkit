<?php

namespace Flow\ThisUndefined;

function plain(): mixed
{
    return $this;
}

$top = $this;

$closure = function () {
    return $this;
};

$arrow = fn() => $this;

class Holder
{
    public static function make(): mixed
    {
        return $this;
    }

    /** @param list<object> $items */
    public function run(array $items): void
    {
        $f = static fn() => $this;
        $g = static function () {
            return $this;
        };
        $i = fn() => $this;
        try {
            $this->log(array_map(static fn(object $o): string => $o::class, $items));
        } catch (\Throwable $e) {
            $this->log([$e->getMessage()]);
        }
    }

    /** @param list<string> $lines */
    private function log(array $lines): void
    {
    }
}
