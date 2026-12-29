<?php
namespace WrittenBetween;
/** @param callable(int): void $run */
function run(callable $run): void { $run(1); }
function twice(callable $run): void { $run(); $run(); }
function anything(): mixed { return 5; }
function writtenAfterItWasMade(): void {
    run(function (int $given): void {
        $held = $given;
        $read = function () use (&$held): void { $seen = $held; echo get_debug_type($seen), "\n"; };
        $held = anything() . 'text';
        $read();
    });
}
function writtenByAnotherOne(): void {
    $held = 1;
    $outer = function () use (&$held): void {
        $read = function () use (&$held): void { $seen = $held; echo get_debug_type($seen), "\n"; };
        $write = function () use (&$held): void { $held = [1]; };
        $read();
        $write();
        $read();
    };
    twice($outer);
}
writtenAfterItWasMade();
writtenByAnotherOne();
