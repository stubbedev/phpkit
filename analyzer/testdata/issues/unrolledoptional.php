<?php

namespace UnrolledOptional;

/** @param array{a?: string, ...<string, string>} $env */
function keys(array $env): void
{
    foreach ($env as $k => $v) {
        echo $k, $v;
    }
    echo $k;
}
