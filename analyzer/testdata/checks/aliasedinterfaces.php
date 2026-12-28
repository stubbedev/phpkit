<?php

namespace AliasedInterfaces;

interface Named {}
class_alias('AliasedInterfaces\Named', 'AliasedInterfaces\Titled');
interface Sized {}

interface Both extends Named, Titled {}
class Twice implements Titled, Named {}
class Once implements Titled, Sized {}
interface Single extends Titled, Sized {}
