<?php

namespace TickedCallbacks;

function ticks(callable $c): void
{
    register_tick_function(static function (int $a): void { echo $a; }, 1);
    register_tick_function(static function (int $a): void { echo $a; });
    register_tick_function(static function (): int { return 1; });
    register_tick_function($c, 1);
    register_tick_function($c);
    register_shutdown_function(static function (int $a): void { echo $a; }, 1);
    register_shutdown_function(static function (int $a): void { echo $a; });
}

/** @param list<int> $rest */
function spread(callable $c, array $rest): void
{
    register_tick_function(static function (int ...$a): void { echo count($a); }, ...$rest);
    register_tick_function($c, ...$rest);
    register_tick_function(static function (string $a): void { echo $a; }, new \stdClass());
}
