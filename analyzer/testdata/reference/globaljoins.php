<?php

namespace GlobalJoins;

/** @param list<string> $files */
function globals(array $files): void
{
    foreach ($files as $id) {
        /** @var array<string, bool> */
        $required = $GLOBALS['loaded'] ?? [];
        if (empty($required[$id])) {
            $required[$id] = true;
            $GLOBALS['loaded'] = $required;
        }
    }
}

function globalsOnce(bool $b): void
{
    if ($b) {
        $GLOBALS['loaded'] = 1;
    }
    echo $GLOBALS['loaded'] ?? 2;
    $GLOBALS['loaded'] = 1;
    echo $GLOBALS['loaded'] ?? 2;
}
