<?php

namespace PHPStan\Reflection;

final class SideEffects
{
	public const WRITES_THIS = 'writes-this';
	public const WRITES_ARGS = 'writes-args';
	public const WRITES_GLOBAL = 'writes-global';
	public const READS_GLOBAL = 'reads-global';
	public const NONDETERMINISTIC = 'nondeterministic';
	public const NONDETERMINISTIC_TIME = 'nondeterministic.time';
	public const IO = 'io';
	public const WARNS = 'warns';
	public const WRITES_GLOBAL_ERROR = 'writes-global.error';
	public const WRITES_GLOBAL_ERROR_JSON = 'writes-global.error.json';
	public const WRITES_GLOBAL_CACHE = 'writes-global.cache';
}
