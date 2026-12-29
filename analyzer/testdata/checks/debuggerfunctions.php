<?php

namespace Checks\DebuggerFunctions;

/** @return array<mixed> */
function covered(callable $run): array
{
    if (\PHP_SAPI !== 'phpdbg') {
        return [];
    }
    \phpdbg_start_oplog();
    $run();
    $data = \phpdbg_end_oplog();

    return $data ?? [];
}

function files(): int
{
    return \PHP_SAPI !== 'phpdbg' ? 0 : count(\phpdbg_get_executable(['files' => []]));
}

print(count(covered(static function (): void {})) . ' ' . files());
