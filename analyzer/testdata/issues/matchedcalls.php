<?php

namespace MatchedCalls;

class Driver
{
    /** @param list<mixed> $listeners */
    public function __construct(private array $listeners)
    {
    }

    public function name(): string
    {
        foreach ($this->listeners as $listener) {
            if ($listener instanceof \Closure) {
                $listener();
            }
            if (is_object($listener) && method_exists($listener, 'asked')) {
                $listener->asked();
            }
        }

        return 'mysql';
    }
}

/** The name is asked for once, so nothing that name() runs changes what the arms compare. */
function port(Driver $driver): int
{
    return match ($driver->name()) {
        'mysql', 'mariadb' => 3306,
        'pgsql' => 5432,
    };
}

function known(Driver $driver): int
{
    return match ($driver->name()) {
        'mysql', 'mariadb' => 3306,
        'pgsql' => 5432,
        default => 0,
    };
}
