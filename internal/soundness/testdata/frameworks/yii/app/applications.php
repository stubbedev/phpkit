<?php

namespace App;

use Yii;

function applications(): void
{
    $app = Yii::$app;
    $payments = Yii::$app->payments;
    $currency = Yii::$app->payments->currency;
    $balance = Yii::$app->payments->balance;
    $located = Yii::$app->get('payments');
    $lenient = Yii::$app->get('payments', false);
    $db = Yii::$app->db;
    $request = Yii::$app->request;
    $response = Yii::$app->get('response');
    $user = Yii::$app->user;
    $identity = Yii::$app->user->identity;
    $got = Yii::$app->user->getIdentity();
    $guest = Yii::$app->user->isGuest;
    $formatter = Yii::$app->formatter;
    $security = Yii::$app->getSecurity();
    $has = Yii::$app->has('payments');
    $name = Yii::$app->name;
    $page = Yii::$app->request->get('page');
}

function containers(): void
{
    $created = Yii::createObject(Payments::class);
    $configured = Yii::createObject(['class' => Payments::class, 'currency' => 'EUR']);
    $aliased = Yii::createObject('gateway');
    $contract = Yii::$container->get(Gateway::class);
    $named = Yii::$container->get('gateway');
    $built = Yii::createObject(fn (): Payments => new Payments());
}

function identities(int $id): void
{
    $person = Person::findOne(1);
    Yii::$app->user->setIdentity($person);
    $identity = Yii::$app->user->identity;
    $guest = Yii::$app->user->isGuest;
}
