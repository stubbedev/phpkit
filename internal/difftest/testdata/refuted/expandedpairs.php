<?php

$undefined = 0;
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined += str_contains($message, 'Undefined variable') ? 1 : 0;

    return true;
});

$expanded = [];
foreach ([['a', 'b'], ['k' => 'v'], ['k' => ['x' => 'y']], ['k' => []], [1 => 'v']] as $value) {
    foreach (['{?v*}', '{?v}', '{v*}', '{+v*}'] as $template) {
        try {
            $expanded[$template][] = \GuzzleHttp\UriTemplate\UriTemplate::expand($template, ['v' => $value]);
        } catch (\InvalidArgumentException) {
            $expanded[$template][] = null;
        }
    }
}
restore_error_handler();

return $undefined === 0 && $expanded['{?v*}'][0] === '?v=a&v=b' && $expanded['{?v*}'][1] === '?k=v' && $expanded['{?v*}'][2] === '?k%5Bx%5D=y';
