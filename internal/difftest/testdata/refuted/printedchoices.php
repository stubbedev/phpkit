<?php

declare(strict_types=1);

use Symfony\Component\Console\Helper\QuestionHelper;
use Symfony\Component\Console\Question\ChoiceQuestion;

error_clear_last();

$stringable = new class {
    public function __toString(): string
    {
        return 'object';
    }
};
$question = new ChoiceQuestion('Which one?', [true, false, 1, 1.5, 'text', $stringable]);
$printed = (new ReflectionMethod(QuestionHelper::class, 'formatChoiceQuestionChoices'))->invoke(new QuestionHelper(), $question, 'info');

return $printed === [
    '  [<info>0</info>] 1',
    '  [<info>1</info>] ',
    '  [<info>2</info>] 1',
    '  [<info>3</info>] 1.5',
    '  [<info>4</info>] text',
    '  [<info>5</info>] object',
]
    && error_get_last() === null;
