<?php

namespace Shape;

function including()
{
    $limit = null;
    include __DIR__ . SETTINGS;
    $kept = $limit;
    include_once __DIR__ . '/more.php';

    return [$kept, $shown->opened(), $more];
}

/** @return array{wide: int, high?: string} */
function sizes(): array
{
    return ['wide' => 1];
}

function extracting()
{
    $high = 4;
    extract(sizes());
    $found = $high;

    return [$wide, $found];
}
