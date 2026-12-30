<?php

function config($key = null, $default = null) {}
function route($name, $parameters = [], $absolute = true): string {}
function view($view = null, $data = [], $mergeData = []) {}

/** @return string|array|null */
function __($key = null, $replace = [], $locale = null) {}
function env($key, $default = null) {}
