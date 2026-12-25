<?php

use Symfony\Component\Console\Formatter\OutputFormatter;

$apply = new ReflectionMethod(OutputFormatter::class, 'applyCurrentStyle');
$notices = [];
set_error_handler(static function (int $level, string $message) use (&$notices): bool {
    $notices[] = $message;

    return true;
});
$settings = ['pcre.jit' => ini_set('pcre.jit', '0'), 'pcre.backtrack_limit' => ini_set('pcre.backtrack_limit', '100')];
$write = static function (int $filled) use ($apply): ?string {
    $lineBreak = false;
    try {
        return $apply->invokeArgs(new OutputFormatter(), [str_repeat("\e[0m", 500)."red\nblue", 4, &$filled, &$lineBreak]);
    } catch (TypeError) {
        return null;
    }
};
try {
    [$full, $begun] = [$write(4), $write(2)];
} finally {
    foreach ($settings as $setting => $value) {
        ini_set($setting, $value);
    }
    restore_error_handler();
}

return $full === null
    && $begun !== null
    && !array_filter($notices, static fn (string $notice): bool => str_contains($notice, 'explode'));
