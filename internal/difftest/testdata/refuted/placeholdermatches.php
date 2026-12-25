<?php

use Symfony\Component\Console\Helper\ProgressBar;
use Symfony\Component\Console\Output\BufferedOutput;

$matched = [];
ProgressBar::setPlaceholderFormatterDefinition('seen', static fn(): string => 'text');
foreach (['%seen%', '%message%', '%absent%', '%message:6s% %seen:-9s%', '%SEEN:4s%', '%message%%absent:3s%', ''] as $format) {
    $output = new BufferedOutput();
    $bar = new ProgressBar($output, 3);
    $bar->setMessage('told');
    $bar->setFormat($format);
    $bar->start();
    $bar->finish();
    preg_replace_callback('{%([a-z\-_]+)(?:\:([^%]+))?%}i', static function (array $matches) use (&$matched): string {
        $matched[] = array_is_list($matches) && count($matches) >= 2 && array_filter($matches, is_string(...)) === $matches;

        return '';
    }, $format);
}

$message = new \ReflectionMethod(ProgressBar::class, 'setMessage');

return count($matched) === 8
    && !in_array(false, $matched, true)
    && (new \ReflectionProperty(ProgressBar::class, 'messages'))->isPrivate()
    && (string) $message->getParameters()[0]->getType() === 'string';
