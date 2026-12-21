<?php
namespace App\FalsyMixed;
/** @return resource */
function opened(mixed $stream)
{
    if ($stream) {
        return $stream;
    }
    if ($stream === null) {
        return \STDERR;
    }
    return $stream;
}
