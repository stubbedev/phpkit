<?php
namespace Agreed\Iteratedkeys;
/**
 * @param array|string $data
 * @return array|string
 */
function rewritten($data) {
    foreach ($data as $key => $value) { $data[$key] = 1; }
    return $data;
}
/** @param array<string, int>|string $data */
function named($data, string $name): void {
    $data[$name] = 1;
    \Agreed\shown($data);
}
