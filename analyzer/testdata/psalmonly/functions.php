<?php

namespace PsalmOnly\Functions;

function one(): void {}
function One(): void {}
if (!\function_exists('PsalmOnly\Functions\two')) {
    function two(): void {}
} else {
    function two(): void {}
}
function three(): void {}

/** @param array<int> $rows */
function reused(array $rows, bool $b): void {
    foreach ($rows as &$row) {
        $row++;
    }
    $row = 1;
    foreach ($rows as &$other) {
        $other++;
    }
    unset($other);
    $other = 1;
    foreach ($rows as $row) {
        echo $row, $other;
    }
}
