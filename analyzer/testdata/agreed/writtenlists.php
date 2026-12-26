<?php
namespace Agreed\Writtenlists;
/** @param array{0?: int, 1?: int} $a */
function behind(array $a): void { $a[2] = 1; if (array_is_list($a)) { \Agreed\shown(1); } else { \Agreed\shown(2); } }
/** @param array{0?: int} $a */
function second(array $a): void { $a[1] = 1; if (array_is_list($a)) { \Agreed\shown(1); } else { \Agreed\shown(2); } }
/** @param array{0: int, 1?: int} $a */
function first(array $a): void { $a[0] = 2; if (array_is_list($a)) { \Agreed\shown(1); } else { \Agreed\shown(2); } }
/** @param array{0: int, 1?: int} $a */
function between(array $a): void { $a[1] = 2; if (array_is_list($a)) { \Agreed\shown(1); } else { \Agreed\shown(2); } }
