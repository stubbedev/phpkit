<?php

use Symfony\Component\Console\Helper\Table;
use Symfony\Component\Console\Helper\TableCell;
use Symfony\Component\Console\Helper\TableCellStyle;
use Symfony\Component\Console\Helper\TableSeparator;
use Symfony\Component\Console\Output\BufferedOutput;

$render = static function (string $style, array $row): string {
    $output = new BufferedOutput();
    (new Table($output))->setStyle($style)->setHeaders(['aaa', 'b'])->setRows([$row])->render();

    return $output->fetch();
};
$styled = new TableCell('x', ['style' => new TableCellStyle(['align' => 'right'])]);

return str_contains($render('default', [new TableSeparator(), 'x']), '|-----| x')
    && $render('default', [$styled, 'long']) !== $render('default', ['x', 'long'])
    && str_contains($render('markdown', ["x\ny", new TableSeparator()]), 'x<br>y');
