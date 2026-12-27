<?php

namespace StoppedHandles;

/** @param resource $handle */
function closedOnce($handle): void
{
    $go = true;
    $stop = function () use (&$go): void {
        $go = false;
    };
    while ($go) {
        fclose($handle);
        $stop();
    }
}

/** @param resource $handle */
function closedAgain($handle, bool $last): void
{
    $go = true;
    $stop = function () use (&$go, $last): void {
        if ($last) {
            $go = false;
        }
    };
    while ($go) {
        fclose($handle);
        $stop();
    }
}
