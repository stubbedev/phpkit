<?php

function config($key = null, $default = null): mixed {}
function route($name, $parameters = [], $absolute = true): string {}
/** @return \Illuminate\View\View */
function view($view = null, $data = [], $mergeData = []) {}
/** @return string|array|null */
function __($key = null, $replace = [], $locale = null) {}
function env($key, $default = null) {}
function app($abstract = null, array $parameters = []): mixed {}
function auth($guard = null): mixed {}
function base_path($path = ''): string {}
