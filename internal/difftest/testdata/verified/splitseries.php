<?php

/** @return array{int, string} */
function parsedSeries(string $joined): array
{
    switch (true) {
        case !str_contains($joined, 'n'):
            return [0, $joined];
    }
    $split = explode('n', $joined);

    return [(int) $split[0], isset($split[1]) && $split[1] ? $split[1] : ''];
}
