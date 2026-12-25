<?php

$undefined = 0;
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined += str_contains($message, 'Undefined variable') ? 1 : 0;

    return true;
});

$timebox = new \Illuminate\Support\Timebox();
$returned = $timebox->call(static fn (): string => 'answer', 1);
$thrown = null;
foreach ([new \RuntimeException('failed'), new \Error('failed', 0)] as $failure) {
    try {
        $timebox->call(static fn () => throw $failure, 1);
    } catch (\Throwable $caught) {
        $thrown[] = $caught === $failure;
    }
}
restore_error_handler();

return $undefined === 0 && $returned === 'answer' && $thrown === [true, true];
