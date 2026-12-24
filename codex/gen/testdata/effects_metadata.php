<?php

use PHPStan\Reflection\SideEffects;

return [
	'anything' => ['effects' => ['*']],
	'clock' => ['effects' => [SideEffects::NONDETERMINISTIC_TIME]],
	'clears' => ['effects' => [SideEffects::WRITES_GLOBAL_CACHE]],
	'copies' => ['effects' => [SideEffects::IO, SideEffects::WRITES_ARGS . '($from, $to, $source)']],
	'decodes' => ['effects' => [SideEffects::WRITES_GLOBAL_ERROR_JSON, SideEffects::WARNS]],
	'encodes' => ['effects' => ['*', SideEffects::WRITES_GLOBAL_CACHE]],
	'every' => ['effects' => [SideEffects::WRITES_ARGS]],
	'length' => ['effects' => []],
	'maps' => ['effects' => [], 'pureUnlessCallableIsImpureParameters' => ['callback' => true]],
	'matches' => ['effects' => [SideEffects::WRITES_GLOBAL_ERROR_JSON], 'pureUnlessParameterPassedParameters' => ['found' => true, 'old' => true]],
	'prints' => ['effects' => [SideEffects::IO]],
	'reads' => ['effects' => [SideEffects::IO, SideEffects::WRITES_ARGS . '($handle)']],
	'resets' => ['effects' => [SideEffects::WRITES_ARGS . '($socket)']],
	'sorts' => ['effects' => [SideEffects::WRITES_ARGS . '($array)']],
	'steps' => ['effects' => [SideEffects::IO, SideEffects::WRITES_THIS]],
	'writes' => ['effects' => [SideEffects::IO]],
];
