<?php

use Symfony\Component\Console\Helper\Helper;
use Symfony\Component\Console\Helper\QuestionHelper;
use Symfony\Component\Console\Helper\Table;
use Symfony\Component\Console\Output\BufferedOutput;
use Symfony\Component\Console\Question\ChoiceQuestion;

$width = new \ReflectionMethod(Helper::class, 'width');
if ((string) $width->getReturnType() !== 'int' || !$width->isStatic()) {
    return false;
}

$choices = new \ReflectionMethod(QuestionHelper::class, 'formatChoiceQuestionChoices');
$shown = $choices->invoke(new QuestionHelper(), new ChoiceQuestion('q', ['a' => 'x', 'long' => 'y', 7 => 'z', '' => 'w', "\u{e9}\0" => 'v']), 'info');
if (count($shown) !== 5) {
    return false;
}

foreach ([[], ['a'], ['a', 'longer', "\u{65e5}", null, 5]] as $headers) {
    $output = new BufferedOutput();
    (new Table($output))->setHeaders($headers)->setRows([['1', "two\nlines", '3'], ['4']])->setVertical()->render();
    if ($output->fetch() === '') {
        return false;
    }
}

return true;
