<?php

use Illuminate\Support\Str;

return array_all(['pluralStudly' => 'array_pop', 'headline' => 'count', 'apa' => 'count'], static function (string $refusing, string $method): bool {
    try {
        Str::$method("\xff");
    } catch (TypeError $error) {
        return str_starts_with($error->getMessage(), $refusing . '(): Argument #1') && $error->getTrace()[0]['function'] === $method
            || $error->getTrace()[0]['function'] === $refusing;
    }

    return false;
});
