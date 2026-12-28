<?php

namespace Reached;

function included(string $file): void
{
    $debug = false;
    include $file;
    if ($debug) {
        echo 'set by a file that is not known';
    }
    $level = 1;
    $kept = 1;
    include __DIR__ . '/settings.php';
    if ($level === 3) {
        echo 'set by a file that is known';
    }
    if ($kept === 2) {
        echo 'never, as the file does not name it';
    }
    $debug = false;
    eval($file);
    if ($debug) {
        echo 'set by eval';
    }
    if ($kept === 2) {
        echo 'set by eval too';
    }
}
