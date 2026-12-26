<?php

namespace Zoo;

interface Animal
{
}

class Dog implements Animal
{
}

class_alias(Dog::class, 'Zoo\Hound');
