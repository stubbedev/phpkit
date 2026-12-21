<?php

namespace Magic;

/**
 * @method int declared()
 * @mixin Target
 */
class Forwarder
{
    /**
     * @param list<mixed> $arguments
     * @return mixed
     */
    public function __call(string $name, array $arguments)
    {
        return null;
    }

    /**
     * @param list<mixed> $arguments
     * @return mixed
     */
    public static function __callStatic(string $name, array $arguments)
    {
        return null;
    }

    public function own(): static
    {
        return $this;
    }
}

class Target
{
    public function mixed(): int
    {
        return 1;
    }
}

function calls(Forwarder $forwarder): int
{
    $forwarder->missing()->chained();
    $forwarder->own()->missing()->property = 1;
    Forwarder::missingStatic()->chained();
    return $forwarder->declared() + $forwarder->mixed();
}
