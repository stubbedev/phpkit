<?php

namespace Guardedlevels;

interface Log
{
}

/** @param mixed $doc */
function a(Log $log, object $o, mixed $m, $doc, string $s): void
{
    if (method_exists($log, 'x')) {
        strlen($log->x());
    }
    if (method_exists($o, 'x')) {
        strlen($o->x());
    }
    if (is_object($m) && method_exists($m, 'x')) {
        strlen($m->x());
    }
    if (method_exists($m, 'x')) {
        strlen($m->x());
    }
    if (method_exists($doc, 'x')) {
        strlen($doc->x());
    }
    if (is_callable([$log, 'y'])) {
        strlen($log->y());
    }
    if (is_callable([$o, 'y'])) {
        strlen($o->y());
    }
}
