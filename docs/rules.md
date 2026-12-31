# Rules

Every rule, by what turns it on. This page is written by the tests: `go test ./internal/readmetest -update`.

A rule of PHPStan's bleeding edge also needs its feature, see [the analyzer](analyzer.md#features).

## Rules of plugins: only with the plugin

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `doctrine-count-argument` | `doctrine.countArgument` |  |
| `doctrine-dql` | `doctrine.dql` |  |
| `doctrine-find-by-argument` | `doctrine.findByArgument` |  |
| `doctrine-find-one-by-argument` | `doctrine.findOneByArgument` |  |
| `doctrine-magic-finder` | `method.notFound` |  |
| `drupal-dependency-injection` | `globalDrupalDependencyInjection.useDependencyInjection` |  |
| `laravel-unknown-binding` |  |  |
| `laravel-unknown-config` |  |  |
| `laravel-unknown-middleware` |  |  |
| `laravel-unknown-route` |  |  |
| `laravel-unknown-translation` |  |  |
| `laravel-unknown-view` |  |  |
| `phpunit-data-provider-class` | `phpunit.dataProviderClass` |  |
| `phpunit-data-provider-method` | `phpunit.dataProviderMethod` |  |
| `phpunit-data-provider-public` | `phpunit.dataProviderPublic` |  |
| `phpunit-data-provider-return` |  |  |
| `phpunit-data-provider-static` | `phpunit.dataProviderStatic` |  |
| `symfony-private-service` | `symfonyContainer.privateService` |  |
| `symfony-undefined-argument` | `symfonyConsole.argumentNotFound` |  |
| `symfony-undefined-option` | `symfonyConsole.optionNotFound` |  |
| `symfony-unknown-route` |  |  |
| `symfony-unknown-service` | `symfonyContainer.serviceNotFound` |  |
| `twig-unknown-template` |  |  |
| `wordpress-action-return` | `return.void` |  |
| `wordpress-filter-return` | `return.missing` |  |
| `wordpress-hook-arguments` | `arguments.count` |  |
| `wordpress-hook-param-count` | `paramTag.count` |  |

## Level 0

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `abstract-instantiation` | `attribute.abstract`, `new.abstract` | `AbstractInstantiation` |
| `abstract-method-call` | `method.callToAbstract`, `staticMethod.callToAbstract` |  |
| `abstract-new-static` | `new.staticInAbstractClassStaticMethod` |  |
| `alias-type-argument-out-of-bound` | `generics.notSubtype` |  |
| `ambiguous-constant-inheritance` |  | `AmbiguousConstantInheritance` |
| `append-read` | `offsetAccess.noDim` |  |
| `buffering-in-output-handler` |  |  |
| `circular-type-alias` | `typeAlias.circular` |  |
| `class-name-of-string` | `classConstant.dynamicString` |  |
| `conflicting-filter-flags` | `filterVar.nullOnFailureAndThrowOnFailure` |  |
| `deprecated-syntax` | `backtick.deprecated`, `cast.deprecated`, `finally.deprecatedReturn` | `DeprecatedSyntax` |
| `disallowed-named-argument` | `argument.named` | `NamedArgumentNotAllowed` |
| `disallowed-subtype` | `class.disallowedSubtype`, `enum.disallowedSubtype`, `interface.disallowedSubtype` | `InheritorViolation` |
| `discarded-result` | `callable.resultDiscarded`, `function.resultDiscarded`, `method.resultDiscarded`, `staticMethod.resultDiscarded` |  |
| `doctrine-count-argument` | `doctrine.countArgument` |  |
| `doctrine-dql` | `doctrine.dql` |  |
| `doctrine-find-by-argument` | `doctrine.findByArgument` |  |
| `doctrine-find-one-by-argument` | `doctrine.findOneByArgument` |  |
| `doctrine-magic-finder` | `method.notFound` |  |
| `drupal-dependency-injection` | `globalDrupalDependencyInjection.useDependencyInjection` |  |
| `duplicate-argument` | `argument.duplicate` | `InvalidNamedArgument` |
| `duplicate-array-key` | `array.duplicateKey` | `DuplicateArrayKey` |
| `duplicate-declaration` | `class.nameInUse`, `closure.useDuplicate`, `enum.nameInUse`, `interface.nameInUse`, `parameter.duplicate`, `trait.nameInUse`, `use.nameInUse` | `DuplicateClass`, `DuplicateConstant`, `DuplicateEnumCase`, `DuplicateParam`, `DuplicateProperty` |
| `duplicate-enum-value` | `enum.duplicateValue` | `DuplicateEnumCaseValue` |
| `duplicate-function` |  | `DuplicateFunction` |
| `duplicate-member` | `class.duplicateConstant`, `class.duplicateMethod`, `class.duplicateProperty`, `enum.duplicateConstant`, `enum.duplicateEnumCase`, `enum.duplicateMethod`, `interface.duplicateConstant`, `interface.duplicateMethod`, `interface.duplicateProperty`, `trait.duplicateConstant`, `trait.duplicateMethod`, `trait.duplicateProperty` | `DuplicateClass`, `DuplicateConstant`, `DuplicateEnumCase`, `DuplicateMethod`, `DuplicateParam`, `DuplicateProperty` |
| `empty-magic-constant` | `magicConstant.outOfClass`, `magicConstant.outOfFunction`, `magicConstant.outOfNamespace`, `magicConstant.outOfTrait` |  |
| `enum-instantiation` | `new.enum` | `UndefinedClass` |
| `excess-alias-type-arguments` | `generics.moreTypes`, `generics.notGeneric` |  |
| `extend-final-class` | `class.extendsFinalByPhpDoc`, `class.extendsFinal` | `InvalidExtendClass` |
| `failing-argument` |  |  |
| `file-whitespace` | `whitespace.bom`, `whitespace.fileEnd` |  |
| `final-private-method` | `method.finalPrivate` | `PrivateFinalMethod` |
| `for-overwrite` | `for.variableOverwrite` | `LoopInvalidation` |
| `forbidden-dynamic-call` | `callable.notSupported` |  |
| `foreach-key-overwrite` | `foreach.keyOverwrite` | `LoopInvalidation` |
| `foreach-value-overwrite` | `foreach.valueOverwrite` | `LoopInvalidation` |
| `ignored-argument` | `argument.unused` | `TooManyArguments` |
| `implicitly-nullable-parameter` | `parameter.implicitlyNullable` |  |
| `impure-override` | `method.impureOverridePureUnlessCallable`, `method.impureOverridePureUnlessParameterPassed`, `method.impure` | `ImmutableDependency` |
| `inaccessible-class-constant` | `classConstant.private`, `classConstant.protected` | `InaccessibleClassConstant` |
| `inaccessible-method` | `attribute.constructorNotPublic`, `method.private`, `method.protected`, `new.privateConstructor`, `new.protectedConstructor`, `staticMethod.private`, `staticMethod.protected` | `InaccessibleMethod` |
| `inaccessible-property` | `assign.propertyPrivateSet`, `assign.propertyProtectedSet`, `assign.staticPropertyPrivateSet`, `assign.staticPropertyProtectedSet`, `property.assignByRef`, `property.private`, `property.protected`, `staticProperty.private`, `staticProperty.protected` | `InaccessibleProperty` |
| `incompatible-constant-override` | `classConstant.final`, `classConstant.missingNativeType`, `classConstant.nativeType`, `classConstant.nonFinal`, `classConstant.value`, `classConstant.visibility`, `enum.caseNativeType`, `enum.caseOverridesFinal` | `LessSpecificClassConstantType`, `OverriddenFinalConstant`, `OverriddenInterfaceConstant` |
| `incompatible-override` | `method.abstractOverridingNonAbstract`, `method.childParameterType`, `method.childReturnType`, `method.nonStatic`, `method.returnByRef`, `method.static`, `parameter.byRef`, `parameter.missing`, `parameter.notByRef`, `parameter.notOptional`, `parameter.notVariadic`, `parameter.variadic` | `ConstructorSignatureMismatch`, `TraitMethodSignatureMismatch` |
| `incompatible-property-override` | `method.parentMethodFinal`, `property.abstractOverridingNonAbstractHook`, `property.extraNativeType`, `property.missingNativeType`, `property.nativeType`, `property.nonStatic`, `property.notReadable`, `property.notWritable`, `property.parentPropertyFinalByPhpDoc`, `property.parentPropertyFinal`, `property.readOnly`, `property.readWrite`, `property.setVisibility`, `property.static`, `property.visibility` | `NonInvariantDocblockPropertyType`, `NonInvariantPropertyType`, `OverriddenFinalProperty`, `OverriddenPropertyAccess` |
| `incompatible-tentative-return` | `method.tentativeReturnType` | `MethodSignatureMustProvideReturnType` |
| `incomplete-alias-type-arguments` | `generics.lessTypes` |  |
| `interface-instantiation` | `new.interface` | `InterfaceInstantiation` |
| `invalid-ancestor-kind` | `class.extendsEnum`, `class.extendsInterface`, `class.extendsTrait`, `classImplements.class`, `classImplements.enum`, `classImplements.trait`, `enumImplements.class`, `enumImplements.enum`, `enumImplements.trait`, `interface.traitUse`, `interfaceExtends.class`, `interfaceExtends.enum`, `interfaceExtends.trait`, `traitUse.class`, `traitUse.enum`, `traitUse.interface` | `InvalidExtendClass`, `InvalidInterfaceImplementation`, `UndefinedClass`, `UndefinedInterface`, `UndefinedTrait` |
| `invalid-assignment-target` | `assign.invalidExpr` |  |
| `invalid-attribute-target` | `attribute.abstract`, `attribute.enum`, `attribute.interface`, `attribute.target`, `attribute.trait`, `class.allowDynamicPropertiesReadonly`, `class.deprecatedAttribute`, `classConstant.overrideAttribute`, `enum.allowDynamicProperties`, `enum.caseOverrideAttribute`, `enum.deprecatedAttribute`, `interface.allowDynamicProperties`, `interface.deprecatedAttribute`, `property.overrideAttribute`, `trait.allowDynamicProperties`, `trait.deprecatedAttribute` | `InvalidAttribute` |
| `invalid-catch` | `catch.notThrowable` | `InvalidCatch` |
| `invalid-class-alias` |  |  |
| `invalid-constant-name` | `classConstant.nameNotString`, `classConstant.nameType` | `InvalidClassConstantType` |
| `invalid-constructor-declaration` | `consistentConstructor.private`, `constructor.returnType` | `MethodSignatureMustOmitReturnType` |
| `invalid-declare` | `declareStrictTypes.notFirst`, `declareStrictTypes.value` | `UnrecognizedStatement` |
| `invalid-dynamic-name` | `method.nameNotString`, `property.nameNotString`, `staticMethod.nameNotString`, `staticProperty.nameNotString`, `variable.nameNotString` |  |
| `invalid-enum-case-value` | `enum.caseType` | `InvalidEnumCaseValue` |
| `invalid-enum-member` | `enum.constructor`, `enum.debugInfoNotSupported`, `enum.destructor`, `enum.magicMethod`, `enum.methodRedeclaration`, `enum.serializable` | `InvalidEnumMethod` |
| `invalid-eval` |  |  |
| `invalid-implementation` |  |  |
| `invalid-instantiation` | `new.nonObject` |  |
| `invalid-jump` | `break.outOfLoop`, `continue.outOfLoop`, `goto.labelUndefined` | `ContinueOutsideLoop` |
| `invalid-named-argument` | `argument.unknown` | `InvalidNamedArgument` |
| `invalid-native-type` |  |  |
| `invalid-no-discard` | `attribute.target` | `InvalidAttribute` |
| `invalid-offset-unset` | `unset.offset` | `InvalidArrayAccess`, `InvalidArrayAssignment`, `PossiblyInvalidArrayAssignment` |
| `invalid-override-attribute` | `classConstant.override`, `enum.caseOverride`, `method.override`, `property.override` | `InvalidOverride` |
| `invalid-property-declaration` | `property.abstractFinalHook`, `property.abstractFinal`, `property.abstractInInterface`, `property.backedGetHookByRef`, `property.readOnlyByPhpDocDefaultValue`, `property.virtualDefault` |  |
| `invalid-regex` | `regexp.pattern` |  |
| `invalid-set-hook-parameter` | `propertySetHook.nativeParameterType`, `propertySetHook.parameterType` | `InvalidPropertyAssignmentValue` |
| `invalid-step-operand` | `postDec.type`, `postInc.type`, `preDec.type`, `preInc.type` | `FalseOperand`, `InvalidOperand`, `MixedOperand`, `NullOperand`, `PossiblyFalseOperand`, `PossiblyInvalidOperand`, `PossiblyNullOperand`, `StringIncrement` |
| `invalid-trait-composition` |  |  |
| `invalid-trait-use` | `instanceof.trait`, `new.trait`, `parameter.trait`, `property.trait`, `return.trait`, `selfOut.trait` | `UndefinedClass` |
| `invalid-traversable-implementation` |  | `InvalidTraversableImplementation` |
| `invalid-type-alias` | `typeAlias.duplicate`, `typeAlias.importedTemplateType`, `typeAlias.invalidName`, `typeAlias.invalidType`, `typeAlias.shadowTemplate`, `typeAlias.unresolvableType` |  |
| `invalid-unset` | `unset.hookedProperty`, `unset.possiblyHookedProperty`, `unset.readOnlyPropertyByPhpDoc`, `unset.readOnlyProperty` | `InaccessibleProperty` |
| `invalid-variable-name` | `assign.this`, `closure.useSuperGlobal`, `closure.useThis`, `global.this`, `parameter.superglobal`, `parameter.this`, `static.this` | `InvalidScope` |
| `laravel-unknown-view` |  |  |
| `less-visible-override` | `method.visibility` | `OverriddenMethodAccess` |
| `mismatched-placeholders` | `argument.fscanf`, `argument.printf`, `argument.sprintf`, `argument.sscanf`, `argument.vprintf`, `argument.vsprintf` | `TooFewArguments`, `TooManyArguments` |
| `missing-argument` | `argument.missing` | `TooFewArguments` |
| `missing-magic-serialization` | `class.serializable` | `DeprecatedInterface` |
| `missing-return-statement` | `return.missing`, `return.never` | `InvalidReturnType` |
| `nested-function` | `function.inner` |  |
| `never-return-statement` | `return.never` |  |
| `non-existent-class-constant` | `classConstant.notFound` | `UndefinedConstant` |
| `non-existent-class` | `attribute.notFound`, `class.notFound`, `interface.notFound`, `trait.notFound` | `UndefinedAttributeClass`, `UndefinedClass`, `UndefinedDocblockClass`, `UndefinedTrait` |
| `non-existent-constant` | `constant.notFound` | `UndefinedConstant` |
| `non-existent-function` | `function.notFound` | `UndefinedFunction` |
| `non-existent-method` | `method.notFound`, `staticMethod.notFound` | `MixedMethodCall`, `PossiblyUndefinedMethod`, `UndefinedClass`, `UndefinedInterfaceMethod`, `UndefinedMethod` |
| `non-public-magic-method` |  |  |
| `non-variable-reference-assignment` |  |  |
| `not-an-attribute` | `attribute.enum`, `attribute.interface`, `attribute.notAttribute`, `attribute.trait` | `InvalidAttribute` |
| `outside-class-scope` | `class.noParent`, `outOfClass.parent`, `outOfClass.self`, `outOfClass.static`, `parameter.noParent`, `return.noParent` | `InvalidParent`, `NonStaticSelfCall`, `ParentNotFound` |
| `override-final-method` | `method.parentMethodFinalByPhpDoc`, `method.parentMethodFinal` | `MethodSignatureMismatch` |
| `phpunit-data-provider-class` | `phpunit.dataProviderClass` |  |
| `phpunit-data-provider-method` | `phpunit.dataProviderMethod` |  |
| `phpunit-data-provider-public` | `phpunit.dataProviderPublic` |  |
| `phpunit-data-provider-return` |  |  |
| `phpunit-data-provider-static` | `phpunit.dataProviderStatic` |  |
| `piped-reference` | `pipe.byRef` | `InvalidPassByReference` |
| `prefixed-class` | `class.prefixed` |  |
| `readonly-mismatch` | `class.nonReadOnly`, `class.readOnly` | `InvalidExtendClass` |
| `repeated-attribute` | `attribute.nonRepeatable` | `InvalidAttribute` |
| `required-after-optional` | `parameter.requiredAfterOptional` | `DeprecatedSyntax` |
| `skipped-argument` | `argument.unknownDefaultValue` | `TooFewArguments` |
| `static-call-to-instance-method` | `method.staticCall`, `staticMethod.nonStatic` | `InvalidStaticInvocation`, `NonStaticSelfCall` |
| `symfony-private-service` | `symfonyContainer.privateService` |  |
| `symfony-undefined-argument` | `symfonyConsole.argumentNotFound` |  |
| `symfony-undefined-option` | `symfonyConsole.optionNotFound` |  |
| `symfony-unknown-service` | `symfonyContainer.serviceNotFound` |  |
| `too-few-arguments` | `arguments.count` | `TooFewArguments` |
| `too-many-arguments` | `arguments.count`, `attribute.noConstructor`, `new.noConstructor` | `TooManyArguments` |
| `trait-constant-access` | `classConstant.onTrait` | `ConstantDeclarationInTrait` |
| `twig-unknown-block` |  |  |
| `twig-unknown-macro` |  |  |
| `twig-unknown-template` |  |  |
| `undefined-type-alias` | `typeAlias.notFound` | `InvalidTypeImport` |
| `undefined-variable` | `unset.variable`, `variable.undefined` | `InvalidScope`, `PossiblyUndefinedGlobalVariable`, `PossiblyUndefinedVariable`, `UndefinedGlobalVariable`, `UndefinedVariable` |
| `undetermined-template` | `method.templateTypeNotInParameter` |  |
| `unimplemented-abstract-method` | `method.abstract` | `UnimplementedAbstractMethod`, `UnimplementedInterfaceMethod` |
| `unimplemented-property` |  |  |
| `uninitialized-readonly-property` | `property.uninitializedReadonlyByPhpDoc`, `property.uninitializedReadonly` | `MissingConstructor`, `PropertyNotSetInConstructor` |
| `unreadable-property` | `property.writeOnly` | `InvalidPropertyFetch` |
| `unresolvable-native-type` | `parameter.unresolvableNativeType`, `property.unresolvableNativeType`, `return.unresolvableNativeType` | `ReservedWord` |
| `unresolvable-return` | `callable.unresolvableReturnType`, `function.unresolvableReturnType`, `method.unresolvableReturnType`, `staticMethod.unresolvableReturnType` |  |
| `unsafe-new-static` | `new.static` | `UnsafeInstantiation` |
| `unwritable-property` | `assign.propertyReadOnly` | `InvalidPropertyAssignment` |
| `useless-void-cast` | `callable.inVoidCast`, `function.inVoidCast`, `method.inVoidCast`, `staticMethod.inVoidCast` |  |
| `void-result-used` | `callable.void`, `function.void`, `method.void`, `staticMethod.void` | `AssignmentToVoid`, `InvalidReturnStatement` |
| `weaker-assert-tag` | `method.childAssertType` |  |
| `wordpress-action-return` | `return.void` |  |
| `wordpress-filter-return` | `return.missing` |  |
| `wordpress-hook-arguments` | `arguments.count` |  |
| `wordpress-hook-param-count` | `paramTag.count` |  |

## Level 1

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `absent-coalesced-offset` | `nullCoalesce.offset` | `InvalidArrayOffset` |
| `foreach-reference-overwrite` | `assign.byRefForeachExpr` | `ReferenceReusedFromConfusingScope` |
| `impossible-coalesce` | `nullCoalesce.expr`, `nullCoalesce.initializedProperty`, `nullCoalesce.offset`, `nullCoalesce.property`, `nullCoalesce.variable` |  |
| `non-existent-magic-method` | `method.notFound`, `staticMethod.notFound` | `UndefinedMagicMethod` |
| `non-existent-magic-property` | `property.notFound`, `staticProperty.notFound` | `UndefinedMagicPropertyAssignment`, `UndefinedMagicPropertyFetch`, `UndefinedPropertyAssignment`, `UndefinedPropertyFetch`, `UndefinedThisPropertyFetch` |
| `non-nullable-coalesce` | `nullCoalesce.expr`, `nullCoalesce.initializedProperty`, `nullCoalesce.offset`, `nullCoalesce.property`, `nullCoalesce.variable` | `RedundantConditionGivenDocblockType`, `RedundantCondition`, `RedundantPropertyInitializationCheck` |
| `possibly-undefined-variable` | `variable.undefined` | `InvalidScope`, `PossiblyUndefinedGlobalVariable`, `PossiblyUndefinedVariable`, `UndefinedGlobalVariable`, `UndefinedVariable` |
| `unnecessary-coalesce` | `nullCoalesce.unnecessary` |  |
| `unused-closure-use-flow` | `closure.unusedUseFlow` |  |
| `unused-closure-use` | `closure.unusedUse` |  |
| `unused-constructor-parameter-flow` | `constructor.unusedParameterFlow` |  |
| `unused-constructor-parameter` | `constructor.unusedParameter` |  |

## Level 2

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `array-to-string-conversion` | `cast.string`, `echo.nonString`, `encapsedStringPart.nonString`, `print.nonString` | `InvalidCast`, `PossiblyInvalidCast` |
| `circular-template` | `generics.circularBound`, `generics.circularDefault` |  |
| `conflicting-template-arguments` | `generics.interfaceConflict` |  |
| `excess-type-arguments` | `generics.moreTypes`, `generics.notGeneric` | `TooManyTemplateParams` |
| `foreign-conditional-subject` | `conditionalType.subjectNotFound` |  |
| `generic-enum` | `enum.generic` |  |
| `impossible-assert-tag` | `assert.impossibleType` |  |
| `impossible-conditional-type` | `conditionalType.alwaysFalse` |  |
| `impure-execution` | `impure.die`, `impure.eval`, `impure.exit`, `impure.include`, `impure.require`, `impure.shellExec` | `ImpureFunctionCall` |
| `impure-function-call` | `impure.functionCall`, `impure.methodCall`, `impure.new`, `possiblyImpure.functionCall`, `possiblyImpure.methodCall`, `possiblyImpure.new` | `ImpureFunctionCall`, `ImpureMethodCall` |
| `impure-generator` | `impure.yieldFrom`, `impure.yield` | `ImpureFunctionCall` |
| `impure-output` | `impure.betweenPhpTags`, `impure.echo`, `impure.print` | `ImpureFunctionCall` |
| `impure-property-write` | `impure.propertyAssign`, `impure.propertyUnset`, `possiblyImpure.propertyAssignByRef` | `ImpureByReferenceAssignment`, `ImpurePropertyAssignment`, `ImpureStaticProperty` |
| `impure-state-access` | `impure.global`, `impure.staticPropertyAccess`, `impure.static`, `impure.superglobal` | `ImpureGlobalVariable`, `ImpureStaticProperty`, `ImpureStaticVariable` |
| `impure-without-effects` | `impureFunction.pure`, `impureMethod.pure` |  |
| `incomplete-type-arguments` | `generics.lessTypes` |  |
| `incorrect-class-case` | `class.nameCase`, `enum.nameCase`, `interface.nameCase`, `trait.nameCase` | `InvalidClass` |
| `internal-usage` | `attribute.internalClass`, `classConstant.internal`, `function.internal`, `method.internal`, `new.internalClass`, `property.internal`, `staticMethod.internal`, `staticProperty.internal`, `traitUse.internalTrait` | `InternalClass`, `InternalFunction`, `InternalProperty` |
| `invalid-ancestor-type` | `generics.notCompatible` | `TooManyTemplateParams` |
| `invalid-call-site-variance` | `generics.callSiteVarianceConflict`, `generics.callSiteVarianceNotAllowed`, `generics.callSiteVarianceRedundant` |  |
| `invalid-class-constant-fetch` | `classConstant.nonObject` |  |
| `invalid-comparison` | `equal.invalid`, `greater.invalid`, `greaterOrEqual.invalid`, `notEqual.invalid`, `smaller.invalid`, `smallerOrEqual.invalid`, `spaceship.invalid` |  |
| `invalid-constant-value` | `classConstant.value` | `InvalidConstantAssignmentValue` |
| `invalid-docblock-tag` | `assert.nonBool`, `assert.property`, `assert.setHook`, `assert.trait`, `assert.unknownExpr`, `assert.unresolvableType`, `classConstant.unresolvableType`, `generics.noParent`, `generics.traitBound`, `generics.trait`, `generics.unresolvable`, `generics.wrongParent`, `methodTag.trait`, `methodTag.unresolvableType`, `mixin.nonObject`, `mixin.trait`, `mixin.unresolvableType`, `paramClosureThis.nonClosure`, `paramImmediatelyInvokedCallable.nonCallable`, `paramLaterInvokedCallable.nonCallable`, `parameter.unresolvableType`, `phpDoc.phpstanTag`, `property.unresolvableType`, `propertyTag.trait`, `propertyTag.unresolvableType`, `requireExtends.duplicate`, `requireExtends.enum`, `requireExtends.finalClass`, `requireExtends.interface`, `requireExtends.onClass`, `requireExtends.onEnum`, `requireExtends.trait`, `requireImplements.class`, `requireImplements.enum`, `requireImplements.onClass`, `requireImplements.onEnum`, `requireImplements.onInterface`, `requireImplements.trait`, `return.unresolvableType`, `sealed.onEnum`, `sealed.onTrait`, `selfOut.static`, `selfOut.type`, `selfOut.unresolvableType`, `typeAlias.trait`, `varTag.misplaced`, `varTag.multipleTags`, `varTag.noVariable`, `varTag.trait`, `varTag.unresolvableType` | `PossiblyInvalidDocblockTag` |
| `invalid-docblock` | `parameter.unresolvableType`, `phpDoc.parseError`, `property.unresolvableType`, `requireExtends.nonObject`, `requireImplements.nonObject`, `return.unresolvableType`, `sealed.nonObject`, `varTag.unresolvableType` | `InvalidDocblock`, `MissingDocblockType` |
| `invalid-function-call` | `callable.inaccessibleMethod`, `callable.nonCallable` | `InvalidFunctionCall`, `MixedFunctionCall`, `NullFunctionCall`, `PossiblyInvalidFunctionCall`, `PossiblyNullFunctionCall` |
| `invalid-method-call` | `method.nonObject`, `staticMethod.nonObject` | `InvalidMethodCall`, `NullReference`, `PossiblyFalseReference`, `PossiblyInvalidMethodCall`, `PossiblyNullReference`, `UndefinedMethod` |
| `invalid-operand` | `assignOp.invalid`, `binaryOp.invalid` | `FalseOperand`, `InvalidOperand`, `MixedOperand`, `NullOperand`, `PossiblyFalseOperand`, `PossiblyInvalidOperand`, `PossiblyNullOperand`, `StringIncrement` |
| `invalid-param-default` | `parameter.defaultValue` | `InvalidParamDefault` |
| `invalid-property-access` | `property.nonObject`, `staticProperty.nonObject` | `InvalidPropertyFetch`, `NullPropertyAssignment`, `NullPropertyFetch`, `PossiblyInvalidPropertyAssignment`, `PossiblyInvalidPropertyFetch`, `PossiblyNullPropertyAssignment`, `PossiblyNullPropertyFetch` |
| `invalid-purity-tag` | `pureFunction.nonOptionalParameterPassed`, `pureFunction.parameterByRef`, `pureFunction.parameterPassedNotByRef`, `pureFunction.redundantUnlessCallable`, `pureFunction.void`, `pureMethod.nonOptionalParameterPassed`, `pureMethod.parameterByRef`, `pureMethod.parameterPassedNotByRef`, `pureMethod.redundantUnlessCallable`, `pureMethod.void` |  |
| `invalid-template-declaration` | `generics.existingClass`, `generics.existingTypeAlias`, `method.shadowTemplate`, `methodTag.shadowTemplate` |  |
| `invalid-template-variance` | `function.variance`, `generics.variance`, `method.variance` | `InvalidTemplateParam` |
| `invalid-throws-tag` | `throws.notThrowable` | `UndefinedDocblockClass` |
| `invalid-unary-operand` | `unaryOp.invalid` |  |
| `mismatching-docblock-constant-type` | `classConstant.phpDocType` | `InvalidConstantAssignmentValue` |
| `mismatching-docblock-param-type` | `parameter.phpDocType` | `MismatchingDocblockParamType` |
| `mismatching-docblock-property-type` | `property.phpDocType` |  |
| `mismatching-docblock-return-type` | `return.phpDocType` | `MismatchingDocblockReturnType` |
| `mismatching-docblock-var-type` | `varTag.nativeType` |  |
| `missing-required-ancestor` | `class.missingExtends`, `class.missingImplements` | `ExtensionRequirementViolation`, `ImplementationRequirementViolation` |
| `non-existent-property` | `property.notFound`, `staticProperty.notFound` | `NoInterfaceProperties`, `UndefinedPropertyAssignment`, `UndefinedPropertyFetch`, `UndefinedThisPropertyAssignment`, `UndefinedThisPropertyFetch` |
| `null-method-call` | `method.nonObject`, `staticMethod.nonObject` | `InvalidMethodCall`, `NullReference`, `PossiblyFalseReference`, `PossiblyInvalidMethodCall`, `PossiblyNullReference` |
| `null-property-access` | `property.nonObject`, `staticProperty.nonObject` | `InvalidPropertyFetch`, `NullPropertyAssignment`, `NullPropertyFetch`, `PossiblyInvalidPropertyAssignment`, `PossiblyInvalidPropertyFetch`, `PossiblyNullPropertyAssignment`, `PossiblyNullPropertyFetch` |
| `object-to-string-conversion` | `cast.string`, `echo.nonString`, `encapsedStringPart.nonString`, `print.nonString` | `InvalidCast`, `PossiblyInvalidCast` |
| `redundant-assert-tag` | `assert.alreadyNarrowedType` |  |
| `redundant-conditional-type` | `conditionalType.alwaysTrue` |  |
| `required-template-after-optional` | `generics.requiredTypeAfterOptional` |  |
| `static-access-mismatch` | `property.staticAccess`, `staticProperty.nonStaticAccess` |  |
| `template-argument-below-lower-bound` |  |  |
| `template-argument-out-of-bound` | `generics.notSubtype` | `InvalidTemplateParam` |
| `template-default-out-of-bound` | `generics.templateDefaultOutOfBounds` |  |
| `unknown-param-tag` | `parameter.notFound` | `InvalidDocblockParamName`, `UnusedDocblockParam` |
| `unknown-var-tag-variable` | `varTag.differentVariable`, `varTag.variableNotFound` |  |
| `unresolvable-constant` | `parameter.unresolvableType`, `property.unresolvableType`, `return.unresolvableType`, `varTag.unresolvableType` | `UnresolvableConstant` |
| `unsafe-static-access` | `staticClassAccess.privateConstant`, `staticClassAccess.privateMethod`, `staticClassAccess.privateProperty` |  |
| `unsupported-template-bound` | `generics.notSupportedBound` |  |
| `void-without-effects` | `void.pure` |  |

## Level 3

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `empty-return-statement` | `return.empty` |  |
| `get-hook-no-read` | `propertyGetHook.noRead` |  |
| `incompatible-constant-type` | `classConstant.type` | `InvalidClassConstantType`, `LessSpecificClassConstantType` |
| `incompatible-parameter-type` | `method.childParameterType` | `ConstructorSignatureMismatch`, `ImplementedParamTypeMismatch`, `MethodSignatureMismatch`, `MoreSpecificImplementedParamType`, `TraitMethodSignatureMismatch` |
| `incompatible-property-type` | `property.phpDocType` |  |
| `incompatible-return-type` | `method.childReturnType` | `ConstructorSignatureMismatch`, `ImplementedReturnTypeMismatch`, `LessSpecificImplementedReturnType`, `MethodSignatureMismatch`, `TraitMethodSignatureMismatch` |
| `invalid-array-access` | `offsetAccess.nonOffsetAccessible` | `InvalidArrayAccess`, `InvalidArrayAssignment`, `MixedArrayAssignment`, `NullArrayAccess`, `PossiblyInvalidArrayAccess`, `PossiblyInvalidArrayAssignment`, `PossiblyNullArrayAccess`, `PossiblyNullArrayAssignment` |
| `invalid-array-offset` | `array.invalidKey`, `offsetAccess.invalidOffset` | `InvalidArrayOffset`, `PossiblyInvalidArrayOffset`, `PossiblyNullArrayOffset` |
| `invalid-array-unpacking` | `arrayUnpacking.nonIterable` | `InvalidOperand`, `PossiblyInvalidOperand` |
| `invalid-clone` | `clone.nonObject` | `InvalidClone`, `MixedClone`, `PossiblyInvalidClone` |
| `invalid-delegation` | `generator.sendType` |  |
| `invalid-destructuring` | `offsetAccess.nonArray` | `InvalidArrayAccess`, `InvalidArrayOffset`, `MixedArrayAccess`, `PossiblyInvalidArrayAccess`, `PossiblyNullArrayAccess` |
| `invalid-iterator` | `foreach.nonIterable`, `generator.nonIterable` | `InvalidIterator`, `NullIterator`, `PossiblyFalseIterator`, `PossiblyInvalidIterator`, `PossiblyNullIterator`, `RawObjectIteration` |
| `invalid-offset-value` | `offsetAssign.valueType` |  |
| `invalid-offset-write` | `offsetAssign.dimType` |  |
| `invalid-property-assignment-value` | `assign.propertyType` | `IncompatibleTypeParameters`, `InvalidPropertyAssignmentValue`, `MixedPropertyTypeCoercion`, `PossiblyFalsePropertyAssignmentValue`, `PossiblyInvalidPropertyAssignmentValue`, `PossiblyNullPropertyAssignmentValue`, `PropertyTypeCoercion` |
| `invalid-property-default` | `property.defaultValue` | `IncompatibleTypeParameters`, `InvalidPropertyAssignmentValue`, `MixedPropertyTypeCoercion`, `PossiblyFalsePropertyAssignmentValue`, `PossiblyInvalidPropertyAssignmentValue`, `PossiblyNullPropertyAssignmentValue`, `PropertyTypeCoercion` |
| `invalid-reference-assignment` | `paramOut.type`, `parameterByRef.type` | `ReferenceConstraintViolation` |
| `invalid-return-statement` | `return.type` | `FalsableReturnStatement`, `IncompatibleTypeParameters`, `InvalidFalsableReturnType`, `InvalidNullableReturnType`, `InvalidReturnStatement`, `InvalidReturnType`, `InvalidToString`, `LessSpecificReturnStatement`, `MixedReturnStatement`, `MixedReturnTypeCoercion`, `MoreSpecificReturnType`, `NullableReturnStatement` |
| `invalid-throw` | `throw.notThrowable` | `InvalidThrow` |
| `invalid-yield` | `generator.keyType`, `generator.valueType` |  |
| `misplaced-yield` | `generator.outOfFunction`, `generator.returnType` |  |
| `readonly-doc-write` | `property.readOnlyByPhpDocAssignByRef`, `property.readOnlyByPhpDocAssignNotInConstructor`, `property.readOnlyByPhpDocAssignNotOnThis`, `property.readOnlyByPhpDocAssignOutOfClass` | `InaccessibleProperty` |
| `readonly-property-write` | `assign.readOnlyPropertyByPhpDoc`, `assign.readOnlyProperty`, `property.readOnlyAssignByRef`, `property.readOnlyAssignNotInConstructor`, `property.readOnlyAssignNotOnThis`, `property.readOnlyAssignOutOfClass` | `InaccessibleProperty` |
| `return-changed-by-finally` | `return.byRefFinally` |  |
| `string-key-unpacking` | `argument.namedNotSupported`, `arrayUnpacking.stringOffset` |  |
| `throws-void-violated` | `throws.void` |  |
| `unassigned-set-hook` | `propertySetHook.noAssign` |  |
| `undefined-array-index` | `offsetAccess.notFound` | `EmptyArrayAccess`, `InvalidArrayOffset`, `NullArrayOffset`, `PossiblyInvalidArrayOffset`, `PossiblyNullArrayAccess`, `PossiblyNullArrayOffset`, `PossiblyUndefinedArrayOffset`, `PossiblyUndefinedIntArrayOffset`, `PossiblyUndefinedStringArrayOffset` |
| `void-expression-used` | `generator.void`, `match.void` | `AssignmentToVoid` |
| `void-return-value` | `return.void` | `InvalidReturnStatement` |

## Level 4

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `already-caught` | `catch.alreadyCaught` |  |
| `dead-catch` | `catch.neverThrown` |  |
| `duplicate-switch-case` | `switch.duplicateCase` |  |
| `empty-iterator` | `foreach.emptyArray` |  |
| `impossible-condition` | `booleanAnd.alwaysFalse`, `booleanAnd.leftAlwaysFalse`, `booleanAnd.rightAlwaysFalse`, `booleanNot.alwaysFalse`, `booleanOr.alwaysFalse`, `booleanOr.leftAlwaysFalse`, `booleanOr.rightAlwaysFalse`, `doWhile.alwaysFalse`, `elseif.alwaysFalse`, `equal.alwaysFalse`, `function.impossibleType`, `greater.alwaysFalse`, `greaterOrEqual.alwaysFalse`, `identical.alwaysFalse`, `if.alwaysFalse`, `instanceof.alwaysFalse`, `logicalAnd.alwaysFalse`, `logicalAnd.leftAlwaysFalse`, `logicalAnd.rightAlwaysFalse`, `logicalOr.alwaysFalse`, `logicalOr.leftAlwaysFalse`, `logicalOr.rightAlwaysFalse`, `logicalXor.leftAlwaysFalse`, `logicalXor.rightAlwaysFalse`, `match.alwaysFalse`, `method.impossibleType`, `notEqual.alwaysFalse`, `notIdentical.alwaysFalse`, `smaller.alwaysFalse`, `smallerOrEqual.alwaysFalse`, `staticMethod.impossibleType`, `ternary.alwaysFalse`, `while.alwaysFalse` | `DocblockTypeContradiction`, `ParadoxicalCondition`, `TypeDoesNotContainNull`, `TypeDoesNotContainType` |
| `impossible-empty` | `empty.expr`, `empty.initializedProperty`, `empty.offset`, `empty.property`, `empty.variable` |  |
| `impossible-haystack-value` | `function.impossibleHaystackValue` |  |
| `impossible-isset` | `isset.expr`, `isset.initializedProperty`, `isset.offset`, `isset.property`, `isset.variable` |  |
| `impossible-switch-case` | `switch.alwaysFalse` |  |
| `invalid-instanceof` | `instanceof.invalidExprType` |  |
| `match-not-exhaustive` | `match.unhandled` | `UnhandledMatchCondition` |
| `overwritten-array-item` | `array.offsetOverwritten` |  |
| `overwritten-assignment` | `assign.overwritten` |  |
| `overwritten-exit-point` | `finally.exitPoint` |  |
| `overwritten-foreach-key` | `foreach.keyOverwritten` |  |
| `overwritten-foreach-value` | `foreach.valueOverwritten` | `UnusedForeachValue` |
| `overwritten-step` | `postDec.overwritten`, `postInc.overwritten`, `preDec.overwritten`, `preInc.overwritten` |  |
| `redundant-assignment` | `assign.redundant` |  |
| `redundant-condition` | `booleanAnd.alwaysTrue`, `booleanAnd.leftAlwaysTrue`, `booleanAnd.rightAlwaysTrue`, `booleanNot.alwaysTrue`, `booleanOr.alwaysTrue`, `booleanOr.leftAlwaysTrue`, `booleanOr.rightAlwaysTrue`, `doWhile.alwaysTrue`, `elseif.alwaysTrue`, `equal.alwaysTrue`, `function.alreadyNarrowedType`, `greater.alwaysTrue`, `greaterOrEqual.alwaysTrue`, `identical.alwaysTrue`, `if.alwaysTrue`, `instanceof.alwaysTrue`, `logicalAnd.alwaysTrue`, `logicalAnd.leftAlwaysTrue`, `logicalAnd.rightAlwaysTrue`, `logicalOr.alwaysTrue`, `logicalOr.leftAlwaysTrue`, `logicalOr.rightAlwaysTrue`, `logicalXor.leftAlwaysTrue`, `logicalXor.rightAlwaysTrue`, `match.alwaysTrue`, `method.alreadyNarrowedType`, `notEqual.alwaysTrue`, `notIdentical.alwaysTrue`, `smaller.alwaysTrue`, `smallerOrEqual.alwaysTrue`, `staticMethod.alreadyNarrowedType`, `ternary.alwaysTrue`, `while.alwaysTrue` | `DocblockTypeContradiction`, `ParadoxicalCondition`, `RedundantConditionGivenDocblockType`, `RedundantCondition`, `TypeDoesNotContainType` |
| `redundant-empty` | `empty.expr`, `empty.initializedProperty`, `empty.offset`, `empty.property`, `empty.variable` |  |
| `redundant-isset` | `isset.expr`, `isset.initializedProperty`, `isset.offset`, `isset.property`, `isset.variable` | `RedundantConditionGivenDocblockType`, `RedundantCondition`, `RedundantPropertyInitializationCheck` |
| `redundant-switch-case` | `switch.alwaysTrue` |  |
| `too-wide-bool` | `paramOut.tooWideBool`, `parameterByRef.tooWideBool`, `property.tooWideBool`, `return.tooWideBool` |  |
| `too-wide-property-type` | `property.unusedType` |  |
| `too-wide-reference-type` | `paramOut.unusedType`, `parameterByRef.unusedType` |  |
| `too-wide-return-type` | `return.unusedType` |  |
| `too-wide-throws-type` | `throws.unusedType` |  |
| `trait-unused` | `trait.unused` |  |
| `unnecessary-nullsafe` | `nullsafe.neverNull` | `RedundantNullsafeOperator` |
| `unreachable-code` | `deadCode.unreachable` | `UnevaluatedCode` |
| `unread-property` | `property.neverRead`, `property.onlyWritten`, `property.unused` |  |
| `unread-variable` | `variable.unused` |  |
| `unused-array-item-flow` | `array.unusedOffsetFlow` |  |
| `unused-array-item` | `array.unusedOffset` |  |
| `unused-assignment-flow` | `assign.unusedFlow` |  |
| `unused-assignment` | `assign.unused` |  |
| `unused-caught-flow` | `catch.unusedVariableFlow` |  |
| `unused-class-constant` | `classConstant.unused` |  |
| `unused-expression` | `booleanAnd.resultUnused`, `booleanOr.resultUnused`, `expr.resultUnused`, `logicalAnd.resultUnused`, `logicalOr.resultUnused`, `logicalXor.resultUnused`, `ternary.resultUnused` |  |
| `unused-foreach-key-flow` | `foreach.unusedKeyFlow` |  |
| `unused-foreach-key` | `foreach.unusedKey` |  |
| `unused-foreach-value-flow` | `foreach.unusedValueFlow` | `UnusedForeachValue` |
| `unused-foreach-value` | `foreach.unusedValue` | `UnusedForeachValue` |
| `unused-local-parameter-flow` | `function.unusedParameterFlow`, `method.unusedParameterFlow` |  |
| `unused-local-parameter` | `function.unusedParameter`, `method.unusedParameter` |  |
| `unused-method` | `method.unused` | `UnusedMethod` |
| `unused-pure-result` | `expr.resultUnused`, `function.resultUnused`, `method.resultUnused`, `new.resultUnused`, `staticMethod.resultUnused` | `UnusedFunctionCall`, `UnusedMethodCall` |
| `unused-step-flow` | `postDec.unusedFlow`, `postInc.unusedFlow`, `preDec.unusedFlow`, `preInc.unusedFlow` |  |
| `unused-step` | `postDec.unused`, `postInc.unused`, `preDec.unused`, `preInc.unused` |  |
| `unwritten-property` | `property.neverWritten`, `property.onlyRead` |  |
| `useless-return-value` | `function.uselessReturnValue` |  |

## Level 5

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `array-values-of-empty` | `arrayValues.empty` |  |
| `array-values-of-list` | `arrayValues.list` | `RedundantFunctionCallGivenDocblockType`, `RedundantFunctionCall` |
| `invalid-argument-unpacking` | `argument.unpackNonIterable` | `ArgumentTypeCoercion`, `IncompatibleTypeParameters`, `InvalidArgument`, `InvalidScalarArgument`, `MixedArgumentTypeCoercion`, `MixedArgument`, `NullArgument`, `PossiblyFalseArgument`, `PossiblyInvalidArgument`, `PossiblyNullArgument` |
| `invalid-argument` | `argument.type` | `ArgumentTypeCoercion`, `IncompatibleTypeParameters`, `InvalidArgument`, `InvalidScalarArgument`, `MixedArgumentTypeCoercion`, `MixedArgument`, `NullArgument`, `PossiblyFalseArgument`, `PossiblyInvalidArgument`, `PossiblyNullArgument` |
| `invalid-date` | `new.dateTimeImmutable`, `new.dateTime` |  |
| `invalid-duration` | `new.dateInterval` |  |
| `invalid-pass-by-reference` | `argument.byRef` | `InvalidPassByReference` |
| `invalid-placeholder-value` | `argument.type` |  |
| `redundant-function-call` | `arrayFilter.alwaysEmpty`, `arrayFilter.empty`, `arrayFilter.same` | `RedundantFunctionCallGivenDocblockType`, `RedundantFunctionCall` |
| `sort-without-effect` | `sortArray.empty`, `sortArray.list`, `sortArray.noop` |  |
| `static-closure-argument` | `argument.staticClosure` |  |
| `too-few-replacements` | `argument.replaceCount` |  |
| `uncastable-array-values` | `argument.type` | `InvalidArgument`, `MixedArgumentTypeCoercion` |
| `unescaped-pattern-delimiter` | `argument.invalidPregQuote` |  |
| `unresolvable-argument-type` | `argument.unresolvableType` | `NoValue` |

## Level 6

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `missing-iterable-value-type` | `missingType.iterableValue` |  |
| `missing-parameter-type` | `missingType.parameter` | `MissingParamType` |
| `missing-property-type` | `missingType.property` | `MissingPropertyType` |
| `missing-return-type` | `missingType.return` | `MissingReturnType` |
| `missing-template-parameter` | `missingType.generics` | `MissingTemplateParam` |
| `missing-type-arguments` | `missingType.generics` |  |
| `unresolvable-template-type` | `argument.templateType` |  |

## Level 7

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `possibly-invalid-argument` | `argument.type` | `ArgumentTypeCoercion`, `IncompatibleTypeParameters`, `InvalidArgument`, `InvalidScalarArgument`, `MixedArgumentTypeCoercion`, `MixedArgument`, `NullArgument`, `PossiblyFalseArgument`, `PossiblyInvalidArgument`, `PossiblyNullArgument`, `PossiblyNullFunctionCall` |
| `possibly-invalid-array-offset` | `array.invalidKey`, `offsetAccess.invalidOffset` | `InvalidArrayOffset`, `PossiblyInvalidArrayOffset`, `PossiblyNullArrayOffset` |
| `possibly-invalid-function-call` | `callable.inaccessibleMethod`, `callable.nonCallable` | `InvalidFunctionCall`, `MixedFunctionCall`, `PossiblyInvalidFunctionCall`, `PossiblyNullFunctionCall` |
| `possibly-invalid-iterator` | `foreach.nonIterable`, `generator.nonIterable` | `InvalidIterator`, `NullIterator`, `PossibleRawObjectIteration`, `PossiblyFalseIterator`, `PossiblyInvalidIterator`, `PossiblyNullIterator` |
| `possibly-invalid-method-call` | `method.nonObject`, `staticMethod.nonObject` | `InvalidMethodCall`, `NullReference`, `PossiblyFalseReference`, `PossiblyInvalidMethodCall`, `PossiblyNullReference` |
| `possibly-invalid-property-access` | `property.nonObject`, `staticProperty.nonObject` | `InvalidPropertyFetch`, `NullPropertyAssignment`, `NullPropertyFetch`, `PossiblyInvalidPropertyAssignment`, `PossiblyInvalidPropertyFetch`, `PossiblyNullPropertyAssignment`, `PossiblyNullPropertyFetch` |
| `possibly-invalid-property-assignment-value` | `assign.propertyType` | `IncompatibleTypeParameters`, `InvalidPropertyAssignmentValue`, `MixedPropertyTypeCoercion`, `PossiblyFalsePropertyAssignmentValue`, `PossiblyInvalidPropertyAssignmentValue`, `PossiblyNullPropertyAssignmentValue`, `PropertyTypeCoercion` |
| `possibly-invalid-return-statement` | `return.type` | `FalsableReturnStatement`, `IncompatibleTypeParameters`, `InvalidFalsableReturnType`, `InvalidNullableReturnType`, `InvalidReturnStatement`, `InvalidReturnType`, `InvalidToString`, `LessSpecificReturnStatement`, `MixedReturnStatement`, `MixedReturnTypeCoercion`, `MoreSpecificReturnType`, `NullableReturnStatement` |
| `possibly-invalid-throw` | `throw.notThrowable` | `InvalidThrow` |
| `possibly-undefined-array-index` | `offsetAccess.notFound` | `PossiblyInvalidArrayOffset`, `PossiblyNullArrayAccess`, `PossiblyNullArrayOffset`, `PossiblyUndefinedArrayOffset`, `PossiblyUndefinedIntArrayOffset`, `PossiblyUndefinedStringArrayOffset` |

## Level 8

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `possibly-null-class-constant-fetch` | `classConstant.nonObject` |  |
| `possibly-null-method-call` | `method.nonObject`, `staticMethod.nonObject` | `InvalidMethodCall`, `NullReference`, `PossiblyFalseReference`, `PossiblyInvalidMethodCall`, `PossiblyNullReference` |
| `possibly-null-property-access` | `property.nonObject`, `staticProperty.nonObject` | `InvalidPropertyFetch`, `NullPropertyAssignment`, `NullPropertyFetch`, `PossiblyInvalidPropertyAssignment`, `PossiblyInvalidPropertyFetch`, `PossiblyNullPropertyAssignment`, `PossiblyNullPropertyFetch` |

## Level 9

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `mixed-array-access` | `offsetAccess.nonOffsetAccessible` | `MixedArrayAccess`, `MixedArrayAssignment`, `PossiblyInvalidArrayAccess` |
| `mixed-class-constant-fetch` | `classConstant.nonObject` |  |
| `mixed-conversion` | `cast.double`, `cast.int`, `cast.string`, `echo.nonString`, `encapsedStringPart.nonString`, `print.nonString` | `MixedArgument`, `MixedOperand` |
| `mixed-iterator` | `foreach.nonIterable` |  |
| `mixed-method-call` | `method.nonObject`, `new.nonObject`, `staticMethod.nonObject` | `MixedMethodCall` |
| `mixed-property-access` | `property.nonObject`, `staticProperty.nonObject` | `MixedPropertyAssignment`, `MixedPropertyFetch` |

## Level 10

No rule of its own: it makes others stricter.

## Strict rules: `EnableStrictRules`

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `closure-uses-this` | `closure.useThis` |  |
| `disallowed-construct` | `backtick.notAllowed`, `empty.notAllowed`, `ternary.shortNotAllowed` | `ForbiddenCode` |
| `dynamic-name-access` | `method.dynamicName`, `property.dynamicName`, `staticMethod.dynamicName`, `staticProperty.dynamicName`, `variable.dynamicName` |  |
| `dynamic-static-method-call` | `staticMethod.dynamicCall` |  |
| `explicit-constructor-call` | `constructor.call` | `DirectConstructorCall` |
| `implicit-array-creation` | `variable.implicitArray` |  |
| `incorrect-name-case` | `class.nameCase`, `enum.nameCase`, `function.nameCase`, `interface.nameCase`, `method.nameCase`, `staticMethod.nameCase`, `trait.nameCase` | `InvalidClass`, `WrongCaseFunction` |
| `loose-comparison` | `equal.notAllowed`, `notEqual.notAllowed` | `LooseEqualityComparison` |
| `loose-function-call` | `arrayFilter.strict`, `function.strict` | `MissingStrictParameter` |
| `mismatched-var-tag` | `varTag.type` |  |
| `missing-parent-constructor-call` | `constructor.missingParentCall` |  |
| `non-boolean-condition` | `booleanAnd.leftNotBoolean`, `booleanAnd.rightNotBoolean`, `booleanNot.exprNotBoolean`, `booleanOr.leftNotBoolean`, `booleanOr.rightNotBoolean`, `doWhile.condNotBoolean`, `elseif.condNotBoolean`, `if.condNotBoolean`, `logicalAnd.leftNotBoolean`, `logicalAnd.rightNotBoolean`, `logicalOr.leftNotBoolean`, `logicalOr.rightNotBoolean`, `ternary.condNotBoolean`, `while.condNotBoolean` |  |
| `non-numeric-operand` | `div.leftNonNumeric`, `div.rightNonNumeric`, `minus.leftNonNumeric`, `minus.rightNonNumeric`, `mod.leftNonNumeric`, `mod.rightNonNumeric`, `mul.leftNonNumeric`, `mul.rightNonNumeric`, `plus.leftNonNumeric`, `plus.rightNonNumeric`, `postDec.nonNumeric`, `postInc.nonNumeric`, `pow.leftNonNumeric`, `pow.rightNonNumeric`, `preDec.nonNumeric`, `preInc.nonNumeric`, `unaryMinus.nonNumeric`, `unaryPlus.nonNumeric` | `FalseOperand`, `InvalidOperand`, `NullOperand`, `PossiblyFalseOperand`, `PossiblyInvalidOperand`, `PossiblyNullOperand`, `StringIncrement` |
| `switch-type-mismatch` | `switch.type` |  |
| `useless-cast` | `cast.useless` | `RedundantCastGivenDocblockType`, `RedundantCast` |

## Psalm rules: `EnablePsalmRules`

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `array-key-coercion` |  | `MixedArrayTypeCoercion` |
| `callback-takes-reference` |  | `CallableByReferenceMismatch` |
| `circular-inheritance` |  | `CircularReference` |
| `continue-targeting-switch` |  | `ContinueTargetingSwitch` |
| `deprecated-usage` | `attribute.deprecated` | `DeprecatedClass`, `DeprecatedConstant`, `DeprecatedFunction`, `DeprecatedInterface`, `DeprecatedMethod`, `DeprecatedProperty`, `DeprecatedTrait` |
| `external-entities` |  | `XmlExternalEntity` |
| `forbidden-function` |  | `ForbiddenCode` |
| `hidden-generator-return` |  | `HiddenGeneratorReturn` |
| `if-this-is-mismatch` |  | `IfThisIsMismatch` |
| `immutable-dependency` |  | `ImmutableDependency` |
| `implicit-float-to-int-cast` |  | `ImplicitFloatToIntCast` |
| `implicit-number-conversion` |  | `InvalidOperand`, `PossiblyInvalidOperand` |
| `implicit-string-cast` |  | `ImplicitToStringCast` |
| `initialization-check` |  | `RedundantPropertyInitializationCheck` |
| `insecure-cookie` |  | `InsecureCookie` |
| `int-mask-comparison` |  | `IntMaskComparison` |
| `invalid-global` |  | `InvalidGlobal` |
| `invalid-literal-argument` |  | `InvalidLiteralArgument` |
| `invalid-return-declaration` |  | `InvalidFalsableReturnType`, `InvalidNullableReturnType`, `InvalidReturnType`, `MixedReturnTypeCoercion`, `MoreSpecificReturnType` |
| `later-deprecated` |  | `DeprecatedClass`, `DeprecatedConstant`, `DeprecatedFunction`, `DeprecatedInterface`, `DeprecatedMethod` |
| `loop-variable-reassigned` |  | `LoopInvalidation` |
| `missing-closure-parameter-type` |  | `MissingClosureParamType` |
| `missing-closure-return-type` |  | `MissingClosureReturnType` |
| `missing-override-attribute` | `classConstant.missingOverride`, `method.missingOverride`, `property.missingOverride` | `MissingOverrideAttribute` |
| `mixed-argument-coercion` |  | `MixedArgumentTypeCoercion` |
| `mixed-array-offset` |  | `MixedArrayOffset` |
| `mixed-assignment` |  | `MixedAssignment` |
| `mixed-property-coercion` |  | `MixedPropertyTypeCoercion` |
| `mixed-return-coercion` |  | `InvalidReturnType`, `MixedReturnTypeCoercion` |
| `mixed-string-offset-assignment` |  | `MixedStringOffsetAssignment` |
| `mutable-dependency` |  | `MutableDependency` |
| `no-enum-properties` |  | `NoEnumProperties` |
| `non-variable-reference-return` |  | `NonVariableReferenceReturn` |
| `parameter-name-mismatch` |  | `ParamNameMismatch` |
| `possibly-false-concatenation` |  | `PossiblyFalseArgument`, `PossiblyFalseOperand` |
| `possibly-null-concatenation` |  | `PossiblyNullArgument`, `PossiblyNullOperand` |
| `redundant-filter-flag` |  | `RedundantFlag` |
| `risky-cast` |  | `RiskyCast` |
| `risky-truthy-falsy-comparison` |  | `RiskyTruthyFalsyComparison` |
| `string-as-class` |  | `InvalidStringClass` |
| `uninitialized-property` | `property.uninitialized` | `MissingConstructor`, `PropertyNotSetInConstructor` |
| `uninitialized-read` | `property.uninitialized` | `UninitializedProperty` |
| `unproven-argument` |  | `ArgumentTypeCoercion` |
| `unsafe-dynamic-instantiation` |  | `UnsafeInstantiation` |
| `unsafe-generic-instantiation` |  | `UnsafeGenericInstantiation` |
| `unset-property` |  | `MissingConstructor`, `PropertyNotSetInConstructor` |
| `untyped-class-constant` |  | `MissingClassConstType` |
| `weak-cipher` |  | `WeakCipher` |
| `weak-hash` |  | `WeakHash` |
| `weak-random` |  | `WeakRandom` |

## Proof rules: `EnableProofRules`

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `kept-reference` |  |  |
| `missing-throws-docblock` |  |  |
| `possible-integer-overflow` |  |  |
| `possibly-numeric-key` |  |  |
| `refused-by-php` |  |  |
| `spent-value` |  |  |
| `uncaught-error` |  |  |
| `unproven-assertion` |  |  |
| `unproven-call` |  |  |
| `unproven-cast` |  |  |
| `unproven-member` |  |  |
| `unproven-offset` |  |  |
| `unproven-operand` |  |  |
| `unproven-return` |  |  |
| `unproven-var-tag` |  |  |
| `unproven-write` |  |  |

## Off until given a severity

| Rule | PHPStan | Psalm |
| --- | --- | --- |
| `changed-behaviour` |  |  |
| `exponential-pattern` |  |  |
| `missing-interface-contract` |  | `MissingInterfaceImmutableAnnotation` |
| `missing-method-contract` |  | `MissingAbstractPureAnnotation` |
| `open-transaction` |  |  |
| `swapped-arguments` |  |  |
| `unnecessary-var-annotation` |  | `UnnecessaryVarAnnotation` |
| `unused-closure-parameter` |  |  |
| `unused-constructor` |  | `UnusedConstructor` |
| `unused-label` | `label.unused` |  |
| `unused-parameter` |  |  |
| `unused-pragma` | `ignore.unmatched` | `UnusedPsalmSuppress` |
| `unused-variable` |  |  |
