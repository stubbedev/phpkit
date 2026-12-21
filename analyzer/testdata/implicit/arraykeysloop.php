<?php

namespace Implicit\ArrayKeysLoop;

/** @return list<mixed> */
function rows(array $files): array
{
    $rows = [];
    foreach (array_keys((array) $files['name']) as $key) {
        $rows[] = $files['name'][$key];
    }
    if (is_array($files['size'])) {
        foreach (array_keys($files['size']) as $key) {
            $rows[] = $files['size'][$key];
        }
    }
    foreach (array_keys($files['error']) as $key) {
        $rows[] = $files['error'][$key];
        $rows[] = $files['other'][$key];
    }

    return $rows;
}
