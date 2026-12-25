<?php

$undefined = 0;
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined += str_contains($message, 'Undefined variable') ? 1 : 0;

    return true;
});

$parts = ['</>', '</info>', '<info>', '<fg=red>', '</fg=red>', '<b>', '</b>', "text\nline"];
$output = new \Symfony\Component\Console\Output\BufferedOutput(decorated: true);
$close = new \ReflectionMethod(\Symfony\Component\Console\Helper\Table::class, 'closeStyles');
$table = new \Symfony\Component\Console\Helper\Table($output);
$closed = [];
foreach ([null, "\n"] as $eol) {
    foreach ($parts as $first) {
        foreach ($parts as $second) {
            foreach ($parts as $third) {
                foreach ($parts as $fourth) {
                    $closed[$first.$second.$third.$fourth] = $close->invoke($table, $first.$second.$third.$fourth, $eol);
                }
            }
        }
    }
}
restore_error_handler();

return $undefined === 0 && $closed["<info><fg=red></info>text\nline"] === "<info><fg=red></info>text\nline" && $closed["<info></fg=red>text\nline</b>"] !== "<info></fg=red>text\nline</b>";
