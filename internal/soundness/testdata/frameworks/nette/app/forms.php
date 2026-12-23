<?php

namespace App;

use Nette\Forms\Form;

function forms(string $value): void
{
    $form = new Form();
    $title = $form->addText('title', 'Title');
    $required = $title->setRequired();
    $age = $form->addInteger('age');
    $check = $form->addCheckbox('agree');
    $select = $form->addSelect('kind', null, ['a' => 'A', 'b' => 'B']);
    $submit = $form->addSubmit('go');
    $container = $form->addContainer('address');
    $city = $container->addText('city');
    $set = $form->setDefaults(['title' => $value, 'agree' => true]);
    $titleControl = $form->getComponent('title');
    $addressControl = $form->getComponent('address');
    $offset = $form['title'];
    $nested = $form['address'];
    $deep = $form['address-city'];
    $titleValue = $title->getValue();
    $checked = $check->getValue();
    $values = $form->getValues('array');
    $object = $form->getValues();
    $errors = $form->getErrors();
    $valid = $form->isValid();
    $method = $form->getMethod();
}
