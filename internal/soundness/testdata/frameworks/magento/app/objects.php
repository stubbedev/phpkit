<?php

namespace App;

use Magento\Framework\DataObject;
use Magento\Framework\Phrase;

function objects(): void
{
    $thing = new Thing(['colour' => 'red', 'size' => ['width' => 2]]);
    $colour = $thing->getColour();
    $missing = $thing->getNothing();
    $set = $thing->setColour('blue');
    $chained = $thing->setColour('red')->setAge(2)->getLabel();
    $has = $thing->hasColour();
    $hasNot = $thing->hasNothing();
    $unset = $thing->unsColour();
    $data = $thing->getData('colour');
    $all = $thing->getData();
    $nested = $thing->getData('size/width');
    $added = $thing->addData(['x' => 1]);
    $empty = $thing->isEmpty();
    $array = $thing->toArray();
    $json = $thing->toJson();
    $string = (new DataObject(['a' => 'b']))->toString();
    $offset = $thing['x'];
    $exists = isset($thing['x']);
    $changed = $thing->hasDataChanges();
}

function phrases(): void
{
    $phrase = new Phrase('Hello %1', ['you']);
    $text = $phrase->getText();
    $arguments = $phrase->getArguments();
    $rendered = $phrase->render();
    $cast = (string) $phrase;
}
