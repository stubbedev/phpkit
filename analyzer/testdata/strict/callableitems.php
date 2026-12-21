<?php

namespace Strict\CallableItems;

final class Table
{
    /** @param array<string, callable> $methods */
    public static function named(array $methods): void
    {
    }

    /** @param list<callable> $methods */
    public static function listed(array $methods): void
    {
    }

    /** @param array{run: callable, all: list<callable>} $methods */
    public static function shaped(array $methods): void
    {
    }
}

Table::named(['write' => 'strlen', 'count' => [new \ArrayObject(), 'count']]);
Table::named(['write' => 'noSuchFunction']);
Table::listed(['strlen', 'trim']);
Table::listed(['strlen', 5]);
Table::shaped(['run' => 'strlen', 'all' => ['trim']]);
Table::shaped(['run' => 'strlen', 'all' => ['noSuchFunction']]);
