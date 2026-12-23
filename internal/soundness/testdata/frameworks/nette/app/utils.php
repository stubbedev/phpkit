<?php

namespace App;

use Nette\Utils\Arrays;
use Nette\Utils\Helpers;
use Nette\Utils\Html;
use Nette\Utils\Validators;

function htmls(string $text): void
{
    $element = Html::el('a');
    $linked = $element->href('/x');
    $set = $element->setTitle($text);
    $added = $element->addClass('one');
    $title = $element->getTitle();
    $absent = $element->getMissing();
    $read = $element->title;
    $texted = $element->setText($text);
    $html = $element->toHtml();
    $attributes = $element->attrs;
}

function helpers(string|false $text, bool $flag, int|false $number): void
{
    $string = Helpers::falseToNull($text);
    $boolean = Helpers::falseToNull($flag);
    $integer = Helpers::falseToNull($number);
}

function objects(string $to): void
{
    $mailer = new Mailer();
    $label = $mailer->label;
    $mailer->onSend[] = function (string $to): void {
    };
    $sent = $mailer->send($to);
}
