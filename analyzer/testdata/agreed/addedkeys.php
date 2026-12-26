<?php
namespace Agreed\Addedkeys;
/** @param array{a?: int, b: int} $a */
function filled(array $a): void { if (array_key_first($a + ['a' => 2]) === 'a') { \Agreed\shown(1); } else { \Agreed\shown(2); } }
/** @param array{a?: int, b?: int} $a */
function both(array $a): void { if (array_key_last($a + ['b' => 1, 'a' => 2]) === 'a') { \Agreed\shown(1); } else { \Agreed\shown(2); } }
/** @param array{0?: int} $a */
function listed(array $a): void { if (array_is_list($a + [1 => 1])) { \Agreed\shown(1); } else { \Agreed\shown(2); } }
