<?php

/**
 * @return ($guard is null ? \Illuminate\Contracts\Auth\Factory : \Illuminate\Contracts\Auth\Guard)
 */
function auth($guard = null)
{
}

/**
 * @template TClass of object
 *
 * @param string|class-string<TClass>|null $abstract
 * @return ($abstract is class-string<TClass> ? TClass : ($abstract is null ? \Illuminate\Foundation\Application : mixed))
 */
function app($abstract = null, array $parameters = [])
{
}

/**
 * @template TClass of object
 *
 * @param string|class-string<TClass> $name
 * @return ($name is class-string<TClass> ? TClass : mixed)
 */
function resolve($name, array $parameters = [])
{
}
