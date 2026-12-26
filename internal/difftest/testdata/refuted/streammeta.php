<?php

use Symfony\Component\Console\Helper\QuestionHelper;
use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\NullOutput;
use Symfony\Component\Console\Question\Question;

$stream = fopen('php://temp', 'w+');
fwrite($stream, "answer\n");
rewind($stream);
$input = new ArrayInput([]);
$input->setStream($stream);

return !array_key_exists('blocked', stream_get_meta_data($stream))
    && (new QuestionHelper())->ask($input, new NullOutput(), new Question('')) === 'answer';
