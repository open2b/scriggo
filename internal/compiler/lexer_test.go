// Copyright 2019 The Scriggo Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package compiler

import (
	"reflect"
	"strings"
	"testing"

	"github.com/open2b/scriggo/ast"
)

var typeTestsText = map[string][]tokenTyp{
	``:                             {},
	`a`:                            {tokenText},
	`{`:                            {tokenText},
	`}`:                            {tokenText},
	`{{a}}`:                        {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	`{{ a }}`:                      {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"{{\ta\n}}":                    {tokenLeftBraces, tokenIdentifier, tokenSemicolon, tokenRightBraces},
	"{{\na\t}}":                    {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"{{\na;\t}}":                   {tokenLeftBraces, tokenIdentifier, tokenSemicolon, tokenRightBraces},
	"{% a := 1 %}":                 {tokenStartStatement, tokenIdentifier, tokenDeclaration, tokenInt, tokenEndStatement},
	"{% a = 2 %}":                  {tokenStartStatement, tokenIdentifier, tokenSimpleAssignment, tokenInt, tokenEndStatement},
	"{% a += 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenAdditionAssignment, tokenInt, tokenEndStatement},
	"{% a -= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenSubtractionAssignment, tokenInt, tokenEndStatement},
	"{% a *= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenMultiplicationAssignment, tokenInt, tokenEndStatement},
	"{% a /= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenDivisionAssignment, tokenInt, tokenEndStatement},
	"{% a %= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenModuloAssignment, tokenInt, tokenEndStatement},
	"{% a &= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenAndAssignment, tokenInt, tokenEndStatement},
	"{% a |= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenOrAssignment, tokenInt, tokenEndStatement},
	"{% a ^= 3 %}":                 {tokenStartStatement, tokenIdentifier, tokenXorAssignment, tokenInt, tokenEndStatement},
	"{% a &^= 3 %}":                {tokenStartStatement, tokenIdentifier, tokenAndNotAssignment, tokenInt, tokenEndStatement},
	"{% a <<= 3 %}":                {tokenStartStatement, tokenIdentifier, tokenLeftShiftAssignment, tokenInt, tokenEndStatement},
	"{% a >>= 3 %}":                {tokenStartStatement, tokenIdentifier, tokenRightShiftAssignment, tokenInt, tokenEndStatement},
	"{% a, ok := b.c %}":           {tokenStartStatement, tokenIdentifier, tokenComma, tokenIdentifier, tokenDeclaration, tokenIdentifier, tokenPeriod, tokenIdentifier, tokenEndStatement},
	"{% a, ok = b.c %}":            {tokenStartStatement, tokenIdentifier, tokenComma, tokenIdentifier, tokenSimpleAssignment, tokenIdentifier, tokenPeriod, tokenIdentifier, tokenEndStatement},
	"{%for()%}":                    {tokenStartStatement, tokenFor, tokenLeftParenthesis, tokenRightParenthesis, tokenEndStatement},
	"{%\tfor()\n%}":                {tokenStartStatement, tokenFor, tokenLeftParenthesis, tokenRightParenthesis, tokenSemicolon, tokenEndStatement},
	"{%\tfor a%}":                  {tokenStartStatement, tokenFor, tokenIdentifier, tokenEndStatement},
	"{% for a;\n\t%}":              {tokenStartStatement, tokenFor, tokenIdentifier, tokenSemicolon, tokenEndStatement},
	"{% for in %}":                 {tokenStartStatement, tokenFor, tokenIn, tokenEndStatement},
	"{% for range %}":              {tokenStartStatement, tokenFor, tokenRange, tokenEndStatement},
	"{%end%}":                      {tokenStartStatement, tokenEnd, tokenEndStatement},
	"{%\tend\n%}":                  {tokenStartStatement, tokenEnd, tokenEndStatement},
	"{% end %}":                    {tokenStartStatement, tokenEnd, tokenEndStatement},
	"{% break %}":                  {tokenStartStatement, tokenBreak, tokenEndStatement},
	"{% continue %}":               {tokenStartStatement, tokenContinue, tokenEndStatement},
	"{% if a %}":                   {tokenStartStatement, tokenIf, tokenIdentifier, tokenEndStatement},
	"{% if a = b; a %}":            {tokenStartStatement, tokenIf, tokenIdentifier, tokenSimpleAssignment, tokenIdentifier, tokenSemicolon, tokenIdentifier, tokenEndStatement},
	"{% if a, ok = b.c; a %}":      {tokenStartStatement, tokenIf, tokenIdentifier, tokenComma, tokenIdentifier, tokenSimpleAssignment, tokenIdentifier, tokenPeriod, tokenIdentifier, tokenSemicolon, tokenIdentifier, tokenEndStatement},
	"{% if not a %}":               {tokenStartStatement, tokenIf, tokenExtendedNot, tokenIdentifier, tokenEndStatement},
	"{% if not 10 + 3 %}":          {tokenStartStatement, tokenIf, tokenExtendedNot, tokenInt, tokenAddition, tokenInt, tokenEndStatement},
	"{% case 42 %}":                {tokenStartStatement, tokenCase, tokenInt, tokenEndStatement},
	"{% case a %}":                 {tokenStartStatement, tokenCase, tokenIdentifier, tokenEndStatement},
	"{% case a < 20 %}":            {tokenStartStatement, tokenCase, tokenIdentifier, tokenLess, tokenInt, tokenEndStatement},
	"{% case a, b %}":              {tokenStartStatement, tokenCase, tokenIdentifier, tokenComma, tokenIdentifier, tokenEndStatement},
	"{% case int, rune %}":         {tokenStartStatement, tokenCase, tokenIdentifier, tokenComma, tokenIdentifier, tokenEndStatement},
	"{% default %}":                {tokenStartStatement, tokenDefault, tokenEndStatement},
	"{% fallthrough %}":            {tokenStartStatement, tokenFallthrough, tokenEndStatement},
	"{% switch a := 5; a %}":       {tokenStartStatement, tokenSwitch, tokenIdentifier, tokenDeclaration, tokenInt, tokenSemicolon, tokenIdentifier, tokenEndStatement},
	"{% switch a %}":               {tokenStartStatement, tokenSwitch, tokenIdentifier, tokenEndStatement},
	"{% switch a.(type) %}":        {tokenStartStatement, tokenSwitch, tokenIdentifier, tokenPeriod, tokenLeftParenthesis, tokenType, tokenRightParenthesis, tokenEndStatement},
	"{% switch v := a.(type) %}":   {tokenStartStatement, tokenSwitch, tokenIdentifier, tokenDeclaration, tokenIdentifier, tokenPeriod, tokenLeftParenthesis, tokenType, tokenRightParenthesis, tokenEndStatement},
	"{% else %}":                   {tokenStartStatement, tokenElse, tokenEndStatement},
	"{% extends \"\" %}":           {tokenStartStatement, tokenExtends, tokenInterpretedString, tokenEndStatement},
	"{% macro a %}":                {tokenStartStatement, tokenMacro, tokenIdentifier, tokenEndStatement},
	"{% macro a html %}":           {tokenStartStatement, tokenMacro, tokenIdentifier, tokenIdentifier, tokenEndStatement},
	"{% macro a(b) %}":             {tokenStartStatement, tokenMacro, tokenIdentifier, tokenLeftParenthesis, tokenIdentifier, tokenRightParenthesis, tokenEndStatement},
	"{% macro a(b) markdown %}":    {tokenStartStatement, tokenMacro, tokenIdentifier, tokenLeftParenthesis, tokenIdentifier, tokenRightParenthesis, tokenIdentifier, tokenEndStatement},
	"{% macro a(b...) %}":          {tokenStartStatement, tokenMacro, tokenIdentifier, tokenLeftParenthesis, tokenIdentifier, tokenEllipsis, tokenRightParenthesis, tokenEndStatement},
	"{{ render \"\" }}":            {tokenLeftBraces, tokenRender, tokenInterpretedString, tokenRightBraces},
	"{% show(5) %}":                {tokenStartStatement, tokenShow, tokenLeftParenthesis, tokenInt, tokenRightParenthesis, tokenEndStatement},
	"{% show `a`, 7, true %}":      {tokenStartStatement, tokenShow, tokenRawString, tokenComma, tokenInt, tokenComma, tokenIdentifier, tokenEndStatement},
	"{%% a := 1  %%}":              {tokenStartStatements, tokenIdentifier, tokenDeclaration, tokenInt, tokenSemicolon, tokenEndStatements},
	"{%% var a int;\na = 1; %%}":   {tokenStartStatements, tokenVar, tokenIdentifier, tokenIdentifier, tokenSemicolon, tokenIdentifier, tokenSimpleAssignment, tokenInt, tokenSemicolon, tokenEndStatements},
	"{# comment #}":                {tokenComment},
	"{# nested {# comment #} #}":   {tokenComment},
	`a{{b}}c`:                      {tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText},
	`{{a}}c`:                       {tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText},
	`{{a}}\n`:                      {tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText},
	`{{a}}{{b}}`:                   {tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"<script></script>":            {tokenText},
	"<style></style>":              {tokenText},
	"<script>{{a}}</script>":       {tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText},
	"<style>{{a}}</style>":         {tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText},
	"<a class=\"{{c}}\"></a>":      {tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText},
	"{{ _ }}":                      {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"{{ __ }}":                     {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"{{ _a }}":                     {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"{{ a5 }}":                     {tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"{{ 3 }}":                      {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ -3 }}":                     {tokenLeftBraces, tokenSubtraction, tokenInt, tokenRightBraces},
	"{{ +3 }}":                     {tokenLeftBraces, tokenAddition, tokenInt, tokenRightBraces},
	"{{ 0 }}":                      {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 2147483647 }}":             {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ -2147483648 }}":            {tokenLeftBraces, tokenSubtraction, tokenInt, tokenRightBraces},
	"{{ .0 }}":                     {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0. }}":                     {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0.0 }}":                    {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 2147483647.2147483647 }}":  {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ -2147483647.2147483647 }}": {tokenLeftBraces, tokenSubtraction, tokenFloat, tokenRightBraces},
	"{{ 2147483647.2147483647214748364721474836472 }}": {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 1 }}":                {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0.1 }}":              {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 1.1 }}":              {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ .1 }}":               {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 3903 }}":             {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 3903.902634 }}":      {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0e0 }}":              {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0E0 }}":              {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 12.90e23 }}":         {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ .1923783E91 }}":      {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0x7f7ffffe }}":       {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0.E1 }}":             {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 01 }}":               {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 01234567 }}":         {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0o1234567 }}":        {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0O1234567 }}":        {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0x12345679ABCDEF }}": {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0X12345679ABCDEF }}": {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0b01 }}":             {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0B01 }}":             {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0o51701 }}":          {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0O51701 }}":          {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0x1b6F.c2Ap15 }}":    {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0.8e-45 }}":          {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 1_2 }}":              {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 1_23_456_789 }}":     {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 1_2.3_4 }}":          {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 1_2.3_4e5_6 }}":      {tokenLeftBraces, tokenFloat, tokenRightBraces},
	"{{ 0_0 }}":              {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0_123_456 }}":        {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0x123_456 }}":        {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0b10_01_1 }}":        {tokenLeftBraces, tokenInt, tokenRightBraces},
	"{{ 0i }}":               {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 5i }}":               {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 0.6i }}":             {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 0.6e2i }}":           {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 066i }}":             {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 069i }}":             {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 084i }}":             {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 0.i }}":              {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ .0i }}":              {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 0xABC.Ap-4i }}":      {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 0xABC.Ap+4i }}":      {tokenLeftBraces, tokenImaginary, tokenRightBraces},
	"{{ 'j' }}":              {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\n' }}":            {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\106' }}":          {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\x6a' }}":          {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\x6A' }}":          {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\377' }}":          {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\u006A' }}":        {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ '\\U0000006A' }}":    {tokenLeftBraces, tokenRune, tokenRightBraces},
	"{{ a + b }}":            {tokenLeftBraces, tokenIdentifier, tokenAddition, tokenIdentifier, tokenRightBraces},
	"{{ a - b }}":            {tokenLeftBraces, tokenIdentifier, tokenSubtraction, tokenIdentifier, tokenRightBraces},
	"{{ a * b }}":            {tokenLeftBraces, tokenIdentifier, tokenMultiplication, tokenIdentifier, tokenRightBraces},
	"{{ a / b }}":            {tokenLeftBraces, tokenIdentifier, tokenDivision, tokenIdentifier, tokenRightBraces},
	"{{ a % b }}":            {tokenLeftBraces, tokenIdentifier, tokenModulo, tokenIdentifier, tokenRightBraces},
	"{{ ( a ) }}":            {tokenLeftBraces, tokenLeftParenthesis, tokenIdentifier, tokenRightParenthesis, tokenRightBraces},
	"{{ a == b }}":           {tokenLeftBraces, tokenIdentifier, tokenEqual, tokenIdentifier, tokenRightBraces},
	"{{ a != b }}":           {tokenLeftBraces, tokenIdentifier, tokenNotEqual, tokenIdentifier, tokenRightBraces},
	"{{ a && b }}":           {tokenLeftBraces, tokenIdentifier, tokenAnd, tokenIdentifier, tokenRightBraces},
	"{{ a || b }}":           {tokenLeftBraces, tokenIdentifier, tokenOr, tokenIdentifier, tokenRightBraces},
	"{{ a < b }}":            {tokenLeftBraces, tokenIdentifier, tokenLess, tokenIdentifier, tokenRightBraces},
	"{{ a <= b }}":           {tokenLeftBraces, tokenIdentifier, tokenLessOrEqual, tokenIdentifier, tokenRightBraces},
	"{{ a > b }}":            {tokenLeftBraces, tokenIdentifier, tokenGreater, tokenIdentifier, tokenRightBraces},
	"{{ a >= b }}":           {tokenLeftBraces, tokenIdentifier, tokenGreaterOrEqual, tokenIdentifier, tokenRightBraces},
	"{{ !a }}":               {tokenLeftBraces, tokenNot, tokenIdentifier, tokenRightBraces},
	"{{ a[5] }}":             {tokenLeftBraces, tokenIdentifier, tokenLeftBracket, tokenInt, tokenRightBracket, tokenRightBraces},
	"{{ &a }}":               {tokenLeftBraces, tokenAmpersand, tokenIdentifier, tokenRightBraces},
	"{{ 4 + &f(2) }}": {tokenLeftBraces, tokenInt, tokenAddition,
		tokenAmpersand, tokenIdentifier, tokenLeftParenthesis, tokenInt, tokenRightParenthesis, tokenRightBraces},
	"{{ *a }}":              {tokenLeftBraces, tokenMultiplication, tokenIdentifier, tokenRightBraces},
	"{{ []*int{} }}":        {tokenLeftBraces, tokenLeftBracket, tokenRightBracket, tokenMultiplication, tokenIdentifier, tokenLeftBrace, tokenRightBrace, tokenRightBraces},
	"{{ a[\"5\"] }}":        {tokenLeftBraces, tokenIdentifier, tokenLeftBracket, tokenInterpretedString, tokenRightBracket, tokenRightBraces},
	"{{ a[:] }}":            {tokenLeftBraces, tokenIdentifier, tokenLeftBracket, tokenColon, tokenRightBracket, tokenRightBraces},
	"{{ a[:8] }}":           {tokenLeftBraces, tokenIdentifier, tokenLeftBracket, tokenColon, tokenInt, tokenRightBracket, tokenRightBraces},
	"{{ a[3:] }}":           {tokenLeftBraces, tokenIdentifier, tokenLeftBracket, tokenInt, tokenColon, tokenRightBracket, tokenRightBraces},
	"{{ a[3:8] }}":          {tokenLeftBraces, tokenIdentifier, tokenLeftBracket, tokenInt, tokenColon, tokenInt, tokenRightBracket, tokenRightBraces},
	"{{ a() }}":             {tokenLeftBraces, tokenIdentifier, tokenLeftParenthesis, tokenRightParenthesis, tokenRightBraces},
	"{{ a(1) }}":            {tokenLeftBraces, tokenIdentifier, tokenLeftParenthesis, tokenInt, tokenRightParenthesis, tokenRightBraces},
	"{{ a(1,2) }}":          {tokenLeftBraces, tokenIdentifier, tokenLeftParenthesis, tokenInt, tokenComma, tokenInt, tokenRightParenthesis, tokenRightBraces},
	"{{ a.b }}":             {tokenLeftBraces, tokenIdentifier, tokenPeriod, tokenIdentifier, tokenRightBraces},
	"{{ \"\" }}":            {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ \"\\u09AF\" }}":     {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ \"\\u09af\" }}":     {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ \"\\U00008a9e\" }}": {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ \"\\U0010FFFF\" }}": {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ \"\\t\" }}":         {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ \"\\u3C2E\\\"\" }}": {tokenLeftBraces, tokenInterpretedString, tokenRightBraces},
	"{{ `` }}":              {tokenLeftBraces, tokenRawString, tokenRightBraces},
	"{{ `\\t` }}":           {tokenLeftBraces, tokenRawString, tokenRightBraces},
	"{{ ( 1 + 2 ) * 3 }}": {tokenLeftBraces, tokenLeftParenthesis, tokenInt, tokenAddition, tokenInt, tokenRightParenthesis,
		tokenMultiplication, tokenInt, tokenRightBraces},
	"{{ map{} }}":                   {tokenLeftBraces, tokenMap, tokenLeftBrace, tokenRightBrace, tokenRightBraces},
	"{{ map{`a`: 6} }}":             {tokenLeftBraces, tokenMap, tokenLeftBrace, tokenRawString, tokenColon, tokenInt, tokenRightBrace, tokenRightBraces},
	"{{ interface{} }}":             {tokenLeftBraces, tokenInterface, tokenLeftBrace, tokenRightBrace, tokenRightBraces},
	"{{ a and b }}":                 {tokenLeftBraces, tokenIdentifier, tokenExtendedAnd, tokenIdentifier, tokenRightBraces},
	"{{ a or b }}":                  {tokenLeftBraces, tokenIdentifier, tokenExtendedOr, tokenIdentifier, tokenRightBraces},
	"{{ a or not b }}":              {tokenLeftBraces, tokenIdentifier, tokenExtendedOr, tokenExtendedNot, tokenIdentifier, tokenRightBraces},
	"{{ a contains b }}":            {tokenLeftBraces, tokenIdentifier, tokenContains, tokenIdentifier, tokenRightBraces},
	"{{ a not contains b }}":        {tokenLeftBraces, tokenIdentifier, tokenExtendedNot, tokenContains, tokenIdentifier, tokenRightBraces},
	"{% raw %}t{% end %}":           {tokenStartStatement, tokenRaw, tokenEndStatement, tokenText, tokenStartStatement, tokenEnd, tokenEndStatement},
	"{% raw %}{% if {% end %}":      {tokenStartStatement, tokenRaw, tokenEndStatement, tokenText, tokenStartStatement, tokenEnd, tokenEndStatement},
	"{% raw %} if %}{% end %}":      {tokenStartStatement, tokenRaw, tokenEndStatement, tokenText, tokenStartStatement, tokenEnd, tokenEndStatement},
	"{{ a default b }}":             {tokenLeftBraces, tokenIdentifier, tokenDefault, tokenIdentifier, tokenRightBraces},
	"{% a = itea; using %}":         {tokenStartStatement, tokenIdentifier, tokenSimpleAssignment, tokenIdentifier, tokenSemicolon, tokenUsing, tokenEndStatement},
	"{% a = itea(); using macro %}": {tokenStartStatement, tokenIdentifier, tokenSimpleAssignment, tokenIdentifier, tokenLeftParenthesis, tokenRightParenthesis, tokenSemicolon, tokenUsing, tokenMacro, tokenEndStatement},
	"<a {% if a %}{% end %}>":       {tokenText, tokenStartStatement, tokenIf, tokenIdentifier, tokenEndStatement, tokenStartStatement, tokenEnd, tokenEndStatement, tokenText},
	"<a {% if a %}b{% end %}>":      {tokenText, tokenStartStatement, tokenIf, tokenIdentifier, tokenEndStatement, tokenText, tokenStartStatement, tokenEnd, tokenEndStatement, tokenText},
	"<a {% if a %}b=\"\"{% end %}>": {tokenText, tokenStartStatement, tokenIf, tokenIdentifier, tokenEndStatement, tokenText, tokenStartStatement, tokenEnd, tokenEndStatement, tokenText},
	"<a {% if a %}b=''{% end %}>":   {tokenText, tokenStartStatement, tokenIf, tokenIdentifier, tokenEndStatement, tokenText, tokenStartStatement, tokenEnd, tokenEndStatement, tokenText},
	"#! /usr/bin/scriggo\n{{ a }}":  {tokenShebangLine, tokenLeftBraces, tokenIdentifier, tokenRightBraces},
	"#! /usr/bin/scriggo":           {tokenShebangLine},
	"#! /usr/bin/scriggo\n":         {tokenShebangLine},
}

var tagWithURLTypes = []tokenTyp{tokenText, tokenStartURL, tokenText, tokenEndURL, tokenText}

var typeTestsHTML = map[string][]tokenTyp{
	`<form action="u">`:       tagWithURLTypes,
	`<blockquote cite="u">`:   tagWithURLTypes,
	`<del cite="u">`:          tagWithURLTypes,
	`<ins cite="u">`:          tagWithURLTypes,
	`<q cite="u">`:            tagWithURLTypes,
	`<object data="u">`:       tagWithURLTypes,
	`<button formaction="u">`: tagWithURLTypes,
	`<input formaction="u">`:  tagWithURLTypes,
	`<a href="u">`:            tagWithURLTypes,
	`<area href="u">`:         tagWithURLTypes,
	`<link href="u">`:         tagWithURLTypes,
	`<base href="u">`:         tagWithURLTypes,
	`<img longdesc="u">`:      tagWithURLTypes,
	`<html manifest="u">`:     tagWithURLTypes,
	`<video poster="u">`:      tagWithURLTypes,
	`<audio src="u">`:         tagWithURLTypes,
	`<embed src="u">`:         tagWithURLTypes,
	`<iframe src="u">`:        tagWithURLTypes,
	`<img src="u">`:           tagWithURLTypes,
	`<input src="u">`:         tagWithURLTypes,
	`<script src="u">`:        tagWithURLTypes,
	`<source src="u">`:        tagWithURLTypes,
	`<track src="u">`:         tagWithURLTypes,
	`<video src="u">`:         tagWithURLTypes,
	`<img srcset="u">`:        tagWithURLTypes,
	`<a data-href="u">`:       tagWithURLTypes,
	`<input data-src="u">`:    tagWithURLTypes,
	`<a my:href="u">`:         tagWithURLTypes,
	`<tag xmlns="u">`:         tagWithURLTypes,
	`<tag xmlns:h="u">`:       tagWithURLTypes,
	`<tag data-src="u">`:      tagWithURLTypes,
	`<tag data-imageurl="u">`: tagWithURLTypes,
	`<tag data-uri-x="u">`:    tagWithURLTypes,
	`<tag data-x-src-x="u">`:  tagWithURLTypes,
}

var typeTestsMarkdown = map[string][]tokenTyp{
	` https://`:                       {tokenText, tokenStartURL, tokenText, tokenEndURL},
	` https://site.com/`:              {tokenText, tokenStartURL, tokenText, tokenEndURL},
	`https://{{ domain }}`:            {tokenStartURL, tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenEndURL},
	`https://site.com/?a={{ v }}`:     {tokenStartURL, tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenEndURL},
	` https://site.com/?a={{ v }} `:   {tokenText, tokenStartURL, tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenEndURL, tokenText},
	`https://{{ domain }}/?a={{ v }}`: {tokenStartURL, tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenText, tokenLeftBraces, tokenIdentifier, tokenRightBraces, tokenEndURL},
}

var typeTestsGo = map[string][]tokenTyp{
	``:                {},
	"a := 3":          {tokenIdentifier, tokenDeclaration, tokenInt, tokenSemicolon},
	"// a comment\n":  {},
	`// a comment`:    {},
	`3`:               {tokenInt, tokenSemicolon},
	`3 // comment`:    {tokenInt, tokenSemicolon},
	"3 // comment\n4": {tokenInt, tokenSemicolon, tokenInt, tokenSemicolon},
	"// a comment\na := 7\n// another comment\n": {tokenIdentifier, tokenDeclaration, tokenInt, tokenSemicolon},
	`/* a comment */`:                     {},
	"/* a comment \n another line */":     {},
	"f()/* a comment\nanother line */g()": {tokenIdentifier, tokenLeftParenthesis, tokenRightParenthesis, tokenSemicolon, tokenIdentifier, tokenLeftParenthesis, tokenRightParenthesis, tokenSemicolon},
	`a = /* comment */ b`:                 {tokenIdentifier, tokenSimpleAssignment, tokenIdentifier, tokenSemicolon},
	"var a":                               {tokenVar, tokenIdentifier, tokenSemicolon},
	"var a int = 5":                       {tokenVar, tokenIdentifier, tokenIdentifier, tokenSimpleAssignment, tokenInt, tokenSemicolon},
	"const b, c = 8, 10":                  {tokenConst, tokenIdentifier, tokenComma, tokenIdentifier, tokenSimpleAssignment, tokenInt, tokenComma, tokenInt, tokenSemicolon},
	"type Int int":                        {tokenType, tokenIdentifier, tokenIdentifier, tokenSemicolon},
	"type stringSlice []string":           {tokenType, tokenIdentifier, tokenLeftBracket, tokenRightBracket, tokenIdentifier, tokenSemicolon},
	"struct { A, B T1 ; C, D T2 }":        {tokenStruct, tokenLeftBrace, tokenIdentifier, tokenComma, tokenIdentifier, tokenIdentifier, tokenSemicolon, tokenIdentifier, tokenComma, tokenIdentifier, tokenIdentifier, tokenRightBrace, tokenSemicolon},
}

var contextTests = map[ast.Context]map[string][]ast.Context{
	ast.ContextText: {
		`a`:                             {ast.ContextText},
		`{{a}}`:                         {ast.ContextText, ast.ContextText, ast.ContextText},
		"<script></script>":             {ast.ContextText},
		"<style></style>":               {ast.ContextText},
		"<script>s{{a}}t</script>{{a}}": {ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText},
		"<style>s{{a}}t</style>{{a}}":   {ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText, ast.ContextText},
	},
	ast.ContextHTML: {
		`a`:                                            {ast.ContextText},
		`{{a}}`:                                        {ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		"<script></script>":                            {ast.ContextText},
		"<style></style>":                              {ast.ContextText},
		"<script>s{{a}}</script>{{a}}":                 {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		"<style>s{{a}}</style>{{a}}":                   {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style>s{{ render "a" }}t</style>`:            {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<script>s{{ render "a" }}t</script>`:          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<style a="{{b}}"></style>`:                    {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<style a="b">{{1}}</style>`:                   {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<script a="{{b}}"></script>`:                  {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<script a="b">{{1}}</script>`:                 {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<![CDATA[<script>{{1}}</script>]]>`:           {ast.ContextText},
		`a<![CDATA[<script>{{1}}</script>]]>{{2}}`:     {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<div {{ attr }}>`:                             {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<div {{ attr }} {{ attr }}>`:                  {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<div{{ attr }}>`:                              {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<div {{ attr }}="45">`:                        {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<div "{{ v }}">`:                              {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<a href="">`:                                  {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<A Href="">`:                                  {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<a href=''>`:                                  {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<a href="u">`:                                 {ast.ContextText, ast.ContextQuotedAttr, ast.ContextText, ast.ContextQuotedAttr, ast.ContextText},
		`<a href='u'>`:                                 {ast.ContextText, ast.ContextQuotedAttr, ast.ContextText, ast.ContextQuotedAttr, ast.ContextText},
		`<a href="{{ u }}">`:                           {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<a href={{ u }}>`:                             {ast.ContextText, ast.ContextUnquotedAttr, ast.ContextUnquotedAttr, ast.ContextUnquotedAttr, ast.ContextUnquotedAttr, ast.ContextUnquotedAttr, ast.ContextText},
		`<a href="a{{ p }}">`:                          {ast.ContextText, ast.ContextQuotedAttr, ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<a href="{% if a %}b{% end %}">`:              {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<a {% if a %}{% end %}>`:                      {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<a {% if a %}b{% end %}>`:                     {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<a {% if a %}b=""{% end %}>`:                  {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<a {% if a %}b=''{% end %}>`:                  {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText},
		`<a class="{{ a }}">`:                          {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<a class="c">{{ a }}`:                         {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<a class='c'>{{ a }}`:                         {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<a class=c>{{ a }}`:                           {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<input type="text" disabled class="{{ a }}">`: {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<input type="text" data-value="{{ a }}">`:     {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		"<style>s{{a}}t</style>{{a}}":                  {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style>{{a}}"{{a}}"</style>`:                  {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextCSSString, ast.ContextCSSString, ast.ContextCSSString, ast.ContextText},
		`<style>"{{a}}"{{a}}</style>`:                  {ast.ContextText, ast.ContextCSSString, ast.ContextCSSString, ast.ContextCSSString, ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<style>{{a}}'{{a}}'</style>`:                  {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextCSSString, ast.ContextCSSString, ast.ContextCSSString, ast.ContextText},
		`<style>'{{a}}'{{a}}</style>`:                  {ast.ContextText, ast.ContextCSSString, ast.ContextCSSString, ast.ContextCSSString, ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<style>'</style>'{{a}}</style>`:               {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
		`<style>"</style>"{{a}}</style>`:               {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
		"<style>s{{a}}</style/>{{a}}":                  {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		"<style>s{{a}}</style\f>{{a}}":                 {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		"<script>s{{a}}</script/>{{a}}":                {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		"<script>s{{a}}</script\f>{{a}}":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		"<script>s{{a}}t</script>{{a}}":                {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script>{{a}}"{{a}}"</script>`:                {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		`<script>"{{a}}"{{a}}</script>`:                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>{{a}}'{{a}}'</script>`:                {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		`<script>'{{a}}'{{a}}</script>`:                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>// it's bad\n{{a}}</script>`:          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>/* it's bad */{{a}}</script>`:         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script async></script>{{ "a" }}`:             {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		`<script type="application/ld+json">s{{a}}t</script>{{a}}`:     {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="application/ld+json">{{a}}"{{a}}"</script>`:     {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextJSONString, ast.ContextJSONString, ast.ContextJSONString, ast.ContextText},
		`<script type="application/ld+json">"{{a}}"{{a}}</script>`:     {ast.ContextText, ast.ContextJSONString, ast.ContextJSONString, ast.ContextJSONString, ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},
		`<script type="application/ld+json">{{a}}'{{a}}'</script>`:     {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},
		`<script type="application/ld+json">'{{a}}'{{a}}</script>`:     {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},
		`<script type="application/ld+json">'</script>'{{a}}</script>`: {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
		`<script type="application/ld+json">"</script>"{{a}}</script>`: {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
		`<script type="application/ld+json" async></script>{{ "a" }}`:  {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		`<script type="application/ld+json">s{{a}}</script>{{a}}`:        {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="application/ld+json">s{{ render "a" }}t</script>`: {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},
		`<script type="application/ld+json" a="{{b}}"></script>`:         {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText},
		`<script type="application/ld+json" a="b">{{1}}</script>`:        {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},

		// Script tag with type attribute.
		`<script type="text/javascript">s{{a}}</script>{{a}}`:   {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type=" text/JavaScript ">s{{a}}</script>{{a}}`: {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type=text/javascript>s{{a}}</script>{{a}}`:     {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type= text/javascript >s{{a}}</script>{{a}}`:   {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="">s{{a}}</script>{{a}}`:                  {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type>s{{a}}</script>{{a}}`:                     {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="text/plain">s{{a}}</script>{{a}}`:        {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type=text/plain>s{{a}}</script>{{a}}`:          {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		// Style tag with type attribute.
		`<style type="text/css">s{{a}}t</style>{{a}}`:   {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style type=" text/CSS ">s{{a}}t</style>{{a}}`: {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style type=text/css>s{{a}}t</style>{{a}}`:     {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style type="">s{{a}}t</style>{{a}}`:           {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style type>s{{a}}t</style>{{a}}`:              {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style type="text/plain">s{{a}}t</style>{{a}}`: {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		// Type attribute whose value is not known at compile time.
		`<script type="{{a}}">s{{a}}</script>{{a}}`:             {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type={{a}}>s{{a}}</script>{{a}}`:               {ast.ContextText, ast.ContextUnquotedAttr, ast.ContextUnquotedAttr, ast.ContextUnquotedAttr, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="text/{# c #}plain">s{{a}}</script>{{a}}`: {ast.ContextText, ast.ContextQuotedAttr, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<style type="{{a}}">s{{a}}t</style>{{a}}`:              {ast.ContextText, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextQuotedAttr, ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		// JavaScript module and other JavaScript types.
		`<script type="module">s{{a}}t</script>{{a}}`:                         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type='module'>s{{a}}t</script>{{a}}`:                         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type=module>s{{a}}t</script>{{a}}`:                           {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="Module">s{{a}}t</script>{{a}}`:                         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type=" module ">s{{a}}t</script>{{a}}`:                       {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="application/javascript">s{{a}}t</script>{{a}}`:         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="text/ecmascript">s{{a}}t</script>{{a}}`:                {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="text/javascript; charset=utf-8">s{{a}}t</script>{{a}}`: {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="TEXT/X-JAVASCRIPT">s{{a}}t</script>{{a}}`:              {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="text/plain">s{{a}}t</script>{{a}}`:                     {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		// JSON types.
		`<script type="application/json">s{{a}}t</script>{{a}}`:                  {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="Application/JSON; charset=utf-8">s{{a}}t</script>{{a}}`:   {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="application/manifest+json">s{{a}}t</script>{{a}}`:         {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type=" application/ld+json ">s{{a}}t</script>{{a}}`:             {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="importmap">s{{a}}t</script>{{a}}`:                         {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="speculationrules">s{{a}}t</script>{{a}}`:                  {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="application/json">{"a": "<script>"}</script>{{a}}`:        {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},
		`<script type="application/json">{"a": "<script>", "b": {{a}}}</script>`: {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},

		// Repeated type attributes, of which browsers use the first.
		`<script type="text/javascript" type="text/plain">{{a}}</script>`:  {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script type="text/javascript" TYPE="text/plain">{{a}}</script>`:  {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script type type="text/plain">{{a}}</script>`:                    {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script type/ type="text/plain">{{a}}</script>`:                   {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script type="text/plain" type="text/javascript">{{a}}</script>`:  {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
		`<style type="text/css" type="text/plain">{{a}}</style>`:           {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<script {% if a %}type {% end %}type="text/plain">{{a}}</script>`: {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},

		// Attribute names read as browsers do.
		`<script x"type="text/plain">{{a}}</script>`:                               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script {{ x }} type="text/plain">{{a}}</script>`:                         {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script type{# c #} type="text/plain">{{a}}</script>`:                     {ast.ContextText, ast.ContextTag, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script {% if a %}defer{% end %} type="text/plain">{{a}}</script>`:        {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
		`<script {% for x in xs %}e typ{% end %} type="text/plain">{{a}}</script>`: {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script {% for x in xs %}defer {% end %}type="text/plain">{{a}}</script>`: {ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextTag, ast.ContextTag, ast.ContextTag, ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},

		// Strings that end with an escaped backslash.
		`<script>'\''{{a}}</script>`:                            {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>'\\'{{a}}</script>`:                            {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>"\\"{{a}}</script>`:                            {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>'\\\\'{{a}}</script>`:                          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>'\\\''{{a}}</script>`:                          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		`<script>'\\{{a}}'</script>`:                            {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		`<style>'\\'{{a}}</style>`:                              {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<style>"\\"{{a}}</style>`:                              {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText},
		`<script type="application/ld+json">"\\"{{a}}</script>`: {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText},

		// JavaScript template literals and regular expressions.
		"<script>`{{a}}`</script>":                    {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ {{a}} }`</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>`a${b}{{a}}`</script>":               {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ `{{a}}` }`</script>":             {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ `b` } {{a}}`</script>":           {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ {b: 1} } {{a}}`</script>":        {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ '}' } {{a}}`</script>":           {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ \"`\" } {{a}}`</script>":         {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ 1 /* } */ } {{a}}`</script>":     {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ /}/.test(b) } {{a}}`</script>":   {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`${ /`/.test(b) } {{a}}`</script>":   {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`\\` {{a}}`</script>":                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`\\${ {{a}} }`</script>":             {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`\\${{a}}`</script>":                 {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>`It's` {{a}}</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>`http://b` {{a}}</script>":           {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>/'/.test(b); {{a}}</script>":         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>/{{a}}/</script>":                    {ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"<script>b = /[/]{{a}}/</script>":             {ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"<script>b = /[{{a}}]/</script>":              {ast.ContextText, ast.ContextJSRegExpClass, ast.ContextJSRegExpClass, ast.ContextJSRegExpClass, ast.ContextText},
		"<script>b = /[\\]{{a}}]/</script>":           {ast.ContextText, ast.ContextJSRegExpClass, ast.ContextJSRegExpClass, ast.ContextJSRegExpClass, ast.ContextText},
		"<script>b = /\\/{{a}}/</script>":             {ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"<script>b = c / d; '{{a}}'</script>":         {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = (c) / '{{a}}'</script>":          {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = c[0] / '{{a}}'</script>":         {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = c +++/{{a}}/</script>":           {ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"<script>b = c++ / '{{a}}'</script>":          {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = /c/g / '{{a}}'</script>":         {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>return /'/.test(b) + {{a}}</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = {{a}} / '{{a}}'</script>":        {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = {% show a %} / '{{a}}'</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>/b\n'{{a}}'</script>":                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>/b/</script>{{a}}":                   {ast.ContextText, ast.ContextHTML, ast.ContextHTML, ast.ContextHTML},

		// HTML-like and hashbang comments.
		"<script><!-- it's\n{{a}}</script>":           {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>  --> it's\n{{a}}</script>":          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>a = 1\n--> it's\n{{a}}</script>":     {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>/* c */ --> it's\n{{a}}</script>":    {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>while (n-->0) r = /{{a}}/;</script>": {ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"<script>while (n-->0) s = '{{a}}';</script>": {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>{{a}} --> '{{a}}'</script>":          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>--> it's\n{{a}}</script>":            {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>#! it's\n{{a}}</script>":             {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>'<!--' + {{a}}</script>":             {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>`<!--` + {{a}}</script>":             {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},

		// Keywords that precede a regular expression.
		"<script>b = typeof /* c */ /'/; {{a}}</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = typeof // c\n/'/; {{a}}</script>":   {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = c.typeofd / '{{a}}'</script>":       {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = c.typeof / '{{a}}'</script>":        {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = [...typeof /'/]; {{a}}</script>":    {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = this.#typeof / '{{a}}'</script>":    {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},

		// Conditions of if, while, for and with statements.
		"<script>if (a) /'/.test(b); {{a}}</script>":                 {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>while (a) /'/.test(b); {{a}}</script>":              {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>for (;;) /'/.test(b); {{a}}</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>with (a) /'/.test(b); {{a}}</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>do b(); while (a) /'/.test(b); {{a}}</script>":      {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>if /* c */ (f(a, (b))) /'/.test(b); {{a}}</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>if\n(a)\n/'/.test(b); {{a}}</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>if (a) (b) / '{{a}}'</script>":                      {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>if (a) b = (c) / '{{a}}'</script>":                  {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = c.if(d) / '{{a}}'</script>":                     {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = this.#for(d) / '{{a}}'</script>":                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = iff(d) / '{{a}}'</script>":                      {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = `${ if_(c) / d }`; '{{a}}'</script>":            {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = o. if (c) / '/' + {{a}}</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = o.\nif (c) / '/' + {{a}}</script>":              {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = o./* c */if (c) / '/' + {{a}}</script>":         {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = o. typeof / '{{a}}'</script>":                   {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = x.y\nreturn /'/.test(x); {{a}}</script>":        {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = [...typeof /'/]; {{a}}</script>; c = x.if(1)":   {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = new /'/.constructor(); {{a}}</script>":          {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>class A extends /'/.constructor {}; {{a}}</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>debugger\n/'/.test(b); {{a}}</script>":              {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script type=\"module\">export default /'/; {{a}}</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = 1.\ntypeof /'/; {{a}}</script>":                 {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = 1_0.\ntypeof /'/; {{a}}</script>":               {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = 08.\ntypeof /'/; {{a}}</script>":                {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = 07.\ntypeof / '{{a}}'</script>":                 {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = 1.5.\ntypeof / '{{a}}'</script>":                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>b = 1e5.\ntypeof / '{{a}}'</script>":                {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>if (a) {{a}}</script>":                              {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},

		// Unicode spaces and line terminators.
		"<script>b =\u00a0/'/; {{a}}</script>":             {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b =\ufeff/'/; {{a}}</script>":             {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>return\u00a0/'/.test(b) + {{a}}</script>": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b =\u00a0typeof /'/; {{a}}</script>":      {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = c\u000b/ d; '{{a}}'</script>":         {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>// c\u2028'{{a}}'</script>":               {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>// c\u2029`{{a}}`</script>":               {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>/b\u2028'{{a}}'</script>":                 {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"<script>a\u2028--> c'\n{{a}}</script>":            {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText},
		"<script>b = \u00e8 / '{{a}}'</script>":            {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
	},
	ast.ContextCSS: {
		`a`:                             {ast.ContextText},
		`'\\'{{a}}`:                     {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS},
		`{{a}}`:                         {ast.ContextCSS, ast.ContextCSS, ast.ContextCSS},
		"<script></script>":             {ast.ContextText},
		"<style></style>":               {ast.ContextText},
		"<script>s{{a}}t</script>{{a}}": {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS},
	},
	ast.ContextCSSString: {
		`a`:       {ast.ContextText},
		`a{{a}}a`: {ast.ContextText, ast.ContextCSSString, ast.ContextCSSString, ast.ContextCSSString, ast.ContextText},
	},
	ast.ContextJS: {
		`a`:                             {ast.ContextText},
		"`{{a}}`":                       {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
		"/{{a}}/":                       {ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"/[{{a}}]/":                     {ast.ContextText, ast.ContextJSRegExpClass, ast.ContextJSRegExpClass, ast.ContextJSRegExpClass, ast.ContextText},
		"`It's` {{a}}":                  {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS},
		`'\\'{{a}}`:                     {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS},
		`"\\"{{a}}`:                     {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS},
		`{{a}}`:                         {ast.ContextJS, ast.ContextJS, ast.ContextJS},
		"<script></script>/":            {ast.ContextText},
		"<style></style>/":              {ast.ContextText},
		"<script>{{a}}t</script>{{a}}/": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
		"<style>s{{a}}t</style>{{a}}/":  {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextJSRegExp, ast.ContextText},
	},
	ast.ContextJSString: {
		`a`:       {ast.ContextText},
		`a{{a}}a`: {ast.ContextText, ast.ContextJSString, ast.ContextJSString, ast.ContextJSString, ast.ContextText},
	},
	ast.ContextJSON: {
		`a`:                             {ast.ContextText},
		`"\\"{{a}}`:                     {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON},
		`{{a}}`:                         {ast.ContextJSON, ast.ContextJSON, ast.ContextJSON},
		"<script></script>":             {ast.ContextText},
		"<style></style>":               {ast.ContextText},
		"<script>s{{a}}t</script>{{a}}": {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON},
		"<style>s{{a}}t</style>{{a}}":   {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON},
	},
	ast.ContextJSONString: {
		`a`:       {ast.ContextText},
		`a{{a}}a`: {ast.ContextText, ast.ContextJSONString, ast.ContextJSONString, ast.ContextJSONString, ast.ContextText},
	},
	ast.ContextMarkdown: {
		`a`:                             {ast.ContextText},
		`a{{a}}a`:                       {ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextText},
		"\ta{{a}}\na{{a}}":              {ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		"\ta{{a}}\n\ta{{a}}":            {ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock},
		"    a{{a}}\na{{a}}":            {ast.ContextText, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		"    a{{a}}\n    a{{a}}":        {ast.ContextText, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextText, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock},
		"a\n\t{{a}}":                    {ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		" \t\n\t{{a}}":                  {ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock},
		"\t \n    {{a}}":                {ast.ContextText, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock},
		"{# #}\n\t{{a}}":                {ast.ContextMarkdown, ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		"<style>s{{a}}t</style>{{a}}":   {ast.ContextText, ast.ContextCSS, ast.ContextCSS, ast.ContextCSS, ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		"<script>s{{a}}t</script>{{a}}": {ast.ContextText, ast.ContextJS, ast.ContextJS, ast.ContextJS, ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		`<script type="application/ld+json">s{{a}}t</script>{{a}}`: {ast.ContextText, ast.ContextJSON, ast.ContextJSON, ast.ContextJSON, ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		`a\{{a}\}a`:                {ast.ContextText},
		`a\<a href="{{a}}}">s</a>`: {ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextText},
		"a\\\n{{a}}":               {ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		`a\`:                       {ast.ContextText},
		"a\n\\[\n\t{{a}}":          {ast.ContextText, ast.ContextMarkdown, ast.ContextMarkdown, ast.ContextMarkdown},
		"\t\\{{a}}":                {ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock},
	},
	ast.ContextTabCodeBlock: {
		`a`:       {ast.ContextText},
		`{{a}}`:   {ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock},
		`a{{a}}a`: {ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextText},
		`\{{a}}`:  {ast.ContextText, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock, ast.ContextTabCodeBlock},
	},
	ast.ContextSpacesCodeBlock: {
		`a`:       {ast.ContextText},
		`{{a}}`:   {ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock},
		`a{{a}}a`: {ast.ContextText, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextText},
		`\{{a}}`:  {ast.ContextText, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock, ast.ContextSpacesCodeBlock},
	},
}

var macroAndUsingContextTests = map[string][]ast.Context{
	// Check context for '%}' tokens only.
	"{% macro a %}{% end %}":                                                 {ast.ContextText, ast.ContextText},
	"{% macro a html %}{% end %}":                                            {ast.ContextHTML, ast.ContextText},
	"{% macro a css %}{% end %}":                                             {ast.ContextCSS, ast.ContextText},
	"{% macro a js %}{% end %}":                                              {ast.ContextJS, ast.ContextText},
	"{% macro a json %}{% end %}":                                            {ast.ContextJSON, ast.ContextText},
	"{% macro a markdown %}{% end %}":                                        {ast.ContextMarkdown, ast.ContextText},
	"{% macro a html %}{% macro b %}{% end %}{% end %}":                      {ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
	"{% macro a %}{% macro b css %}{% end %}{% end %}":                       {ast.ContextText, ast.ContextCSS, ast.ContextText, ast.ContextText},
	"{% macro a html %}{% macro b css %}{% end %}{% end %}":                  {ast.ContextHTML, ast.ContextCSS, ast.ContextHTML, ast.ContextText},
	"{% macro a html %}{% if true %}{% end %}{% end %}":                      {ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
	"{% macro a html %}{% for %}{% end %}{% end %}":                          {ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
	"{% macro a html %}{% switch %}{% end %}{% end %}":                       {ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
	"{% macro a html %}{% select %}{% end %}{% end %}":                       {ast.ContextHTML, ast.ContextHTML, ast.ContextHTML, ast.ContextText},
	"{% macro a html %}{% var b int %}{% end %}":                             {ast.ContextHTML, ast.ContextHTML, ast.ContextText},
	"{% macro html %}{% end %}":                                              {ast.ContextText, ast.ContextText},
	"{% macro html html %}{% end %}":                                         {ast.ContextHTML, ast.ContextText},
	"{% macro a(b html) %}{% end %}":                                         {ast.ContextText, ast.ContextText},
	"{% macro a(b html) css %}{% end %}":                                     {ast.ContextCSS, ast.ContextText},
	"{% macro /* */ html %}{% end %}":                                        {ast.ContextText, ast.ContextText},
	"{% macro html /* */ %}{% end %}":                                        {ast.ContextText, ast.ContextText},
	"{% macro a js /* */ %}{% end %}":                                        {ast.ContextJS, ast.ContextText},
	"{% macro a\njs\n%}{% end %}":                                            {ast.ContextJS, ast.ContextText},
	"{% macro a\njs\n// comment\n%}{% end %}":                                {ast.ContextJS, ast.ContextText},
	"{% macro a js %}{% for %}{% macro b css %}{% end %}{% end %}{% end %}":  {ast.ContextJS, ast.ContextJS, ast.ContextCSS, ast.ContextJS, ast.ContextJS, ast.ContextText},
	"{% if a %}{% macro b css %}{% end %}{% macro c js %}{% end %}{% end %}": {ast.ContextText, ast.ContextCSS, ast.ContextText, ast.ContextJS, ast.ContextText, ast.ContextText},
	"{% show itea; using %}{% end %}":                                        {ast.ContextText, ast.ContextText},
	"{% show itea; using html %}{% end %}":                                   {ast.ContextHTML, ast.ContextText},
	"{% show itea; using js %}{% end %}":                                     {ast.ContextJS, ast.ContextText},
	"{% show itea; using macro %}{% end %}":                                  {ast.ContextText, ast.ContextText},
	"{% show itea; using macro html %}{% end %}":                             {ast.ContextHTML, ast.ContextText},
	"{% show itea; using /* */ js %}{% end %}":                               {ast.ContextJS, ast.ContextText},
	"{% show itea; using markdown %}{% macro a html %}{% end %}{% end %}":    {ast.ContextMarkdown, ast.ContextHTML, ast.ContextMarkdown, ast.ContextText},
	"{% macro a html %}{% show itea; using js %}{% end %}{% end %}":          {ast.ContextHTML, ast.ContextJS, ast.ContextHTML, ast.ContextText},
}

var positionTests = []struct {
	src string
	pos []ast.Position
}{
	{"a", []ast.Position{
		{1, 1, 0, 0}}},
	{"\n", []ast.Position{
		{1, 1, 0, 0}}},
	{"\n\r", []ast.Position{
		{1, 1, 0, 1}}},
	{"{{a}}", []ast.Position{
		{1, 1, 0, 1}, {1, 3, 2, 2}, {1, 4, 3, 4}}},
	{"\n{{a}}", []ast.Position{
		{1, 1, 0, 0},
		{2, 1, 1, 2}, {2, 3, 3, 3}, {2, 4, 4, 5}}},
	{"\n\r{{a}}", []ast.Position{
		{1, 1, 0, 1},
		{2, 1, 2, 3}, {2, 3, 4, 4}, {2, 4, 5, 6}}},
	{"{{`a`}}", []ast.Position{
		{1, 1, 0, 1}, {1, 3, 2, 4}, {1, 6, 5, 6}}},
	{"{{a.b}}", []ast.Position{
		{1, 1, 0, 1}, {1, 3, 2, 2}, {1, 4, 3, 3}, {1, 5, 4, 4}, {1, 6, 5, 6}}},
	{"{{1\t+\n2}}", []ast.Position{
		{1, 1, 0, 1}, {1, 3, 2, 2}, {1, 5, 4, 4}, {2, 1, 6, 6}, {2, 2, 7, 8}}},
	{"{{a}}\n{{b}}", []ast.Position{
		{1, 1, 0, 1}, {1, 3, 2, 2}, {1, 4, 3, 4}, {1, 6, 5, 5},
		{2, 1, 6, 7}, {2, 3, 8, 8}, {2, 4, 9, 10}}},
	{"<b c=\n{{\na}}>", []ast.Position{
		{1, 1, 0, 5}, {2, 1, 6, 7}, {3, 1, 9, 9}, {3, 2, 10, 11}, {3, 4, 12, 12}}},
	{"{{a}}\n<b\nc=\"{{a}}\">\n{{a}}", []ast.Position{
		{1, 1, 0, 1}, {1, 3, 2, 2}, {1, 4, 3, 4}, {1, 6, 5, 11},
		{3, 4, 12, 13}, {3, 6, 14, 14}, {3, 7, 15, 16}, {3, 9, 17, 19},
		{4, 1, 20, 21}, {4, 3, 22, 22}, {4, 4, 23, 24}}},
	{"a<![CDATA[a\nb]]>b{{a}}", []ast.Position{
		{1, 1, 0, 16}, {2, 6, 17, 18}, {2, 8, 19, 19}, {2, 9, 20, 21}}},
	{"a{# a #}b", []ast.Position{
		{1, 1, 0, 0}, {1, 2, 1, 7}, {1, 9, 8, 8}}},
	{"a{# 本 #}b", []ast.Position{
		{1, 1, 0, 0}, {1, 2, 1, 9}, {1, 9, 10, 10}}},
}

var scanTagTests = []struct {
	src    string
	tag    string
	p      int
	line   int
	column int
}{
	{"a ", "a", 1, 1, 2},
	{"img\n", "img", 3, 1, 4},
	{"href\t", "href", 4, 1, 5},
	{"a", "a", 1, 1, 2},
	{"a5 ", "a5", 2, 1, 3},
	{" ", "", 0, 1, 1},
	{"\n", "", 0, 1, 1},
	{"5 ", "", 0, 1, 1},
	{" a", "", 0, 1, 1},
	{"a-b ", "a-b", 3, 1, 4},
	{"x:a ", "x:a", 3, 1, 4},
	{"aà ", "aà", 3, 1, 3},
}

var scanAttributeTests = []struct {
	src    string
	attr   string
	value  bool
	quote  byte
	p      int
	line   int
	column int
}{
	{"href=\"h", "href", true, '"', 5, 1, 6},
	{"href='h", "href", true, '\'', 5, 1, 6},
	{"src = \"h", "src", true, '"', 6, 1, 7},
	{"src\n= \"h", "src", true, '"', 6, 2, 3},
	{"src =\n\"h", "src", true, '"', 6, 2, 1},
	{"src\t\t=\n\"h", "src", true, '"', 7, 2, 1},
	{"a='h", "a", true, '\'', 2, 1, 3},
	{"src=h", "src", true, 0, 4, 1, 5},
	{"src=\n\th", "src", true, 0, 6, 2, 2},
	{"src=/a/b", "src", true, 0, 4, 1, 5},
	{"src=>", "src", false, 0, 4, 1, 5},
	{"src=/>", "src", true, 0, 4, 1, 5},
	{"src>", "src", false, 0, 3, 1, 4},
	{"src img", "src", false, 0, 4, 1, 5},
	{"a\"b='h", "a\"b", true, '\'', 4, 1, 5},
	{"=a b", "=a", false, 0, 3, 1, 4},
	{"src", "", false, 0, 3, 1, 4},
	{"src=", "", false, 0, 4, 1, 5},
	{"src ", "", false, 0, 4, 1, 5},
	{"s5c='h", "s5c", true, '\'', 4, 1, 5},
	{"本='h", "本", true, '\'', 4, 1, 3},
	{"a本-€本b='h", "a本-€本b", true, '\'', 13, 1, 8},
	{"5c=\"", "5c", true, '"', 3, 1, 4},
	{"x:a=b", "x:a", true, 0, 4, 1, 5},
	{"data-x=y", "data-x", true, 0, 7, 1, 8},
}

func testLexerTypes(t *testing.T, test map[string][]tokenTyp, isTemplate bool, format ast.Format) {
TYPES:
	for source, types := range test {
		var lex *lexer
		if isTemplate {
			lex = scanTemplate([]byte(source), format, false)
		} else {
			lex = scanProgram([]byte(source))
		}
		var i int
		for tok := range lex.Tokens() {
			if tok.typ == tokenEOF {
				break
			}
			if i >= len(types) {
				t.Errorf("source: %q, unexpected %s\n", source, tok)
				continue TYPES
			}
			if tok.typ != types[i] {
				t.Errorf("source: %q, unexpected %s, expecting %s\n", source, tok, types[i])
				continue TYPES
			}
			i++
		}
		if lex.err != nil {
			t.Errorf("source: %q, error %s\n", source, lex.err)
		}
		if i < len(types) {
			t.Errorf("source: %q, less types\n", source)
		}
	}
}

func TestLexerTypesText(t *testing.T) {
	testLexerTypes(t, typeTestsText, true, ast.FormatText)
}

func TestLexerTypesHTML(t *testing.T) {
	testLexerTypes(t, typeTestsHTML, true, ast.FormatHTML)
}

func TestLexerTypesMarkdown(t *testing.T) {
	testLexerTypes(t, typeTestsMarkdown, true, ast.FormatMarkdown)
}

func TestLexerTypesGo(t *testing.T) {
	testLexerTypes(t, typeTestsGo, false, ast.FormatText)
}

func TestLexerContexts(t *testing.T) {
CONTEXTS:
	for ctx, tests := range contextTests {
		for source, contexts := range tests {
			text := []byte(source)
			lex := &lexer{
				text:           text,
				src:            text,
				line:           1,
				column:         1,
				ctx:            ctx,
				tokens:         make(chan token, 20),
				templateSyntax: true,
			}
			lex.tag.ctx = ast.ContextHTML
			go lex.scan()
			var i int
			for tok := range lex.Tokens() {
				if tok.typ == tokenEOF {
					break
				}
				if i >= len(contexts) {
					t.Errorf("source: %q, missing context in test\n", source)
					continue CONTEXTS
				}
				if tok.ctx != contexts[i] {
					t.Errorf("source: %q, for %s unexpected %s, expecting %s\n", source, tok, tok.ctx, contexts[i])
					continue CONTEXTS
				}
				i++
			}
			if lex.err != nil {
				t.Errorf("source: %q, error %s\n", source, lex.err)
			}
			if i < len(contexts) {
				t.Errorf("source: %q, less contexts\n", source)
			}
		}
	}
}

var stringEscapeErrorTests = []struct {
	format      ast.Format
	src         string
	noParseShow bool
	err         string
}{
	{ast.FormatHTML, `<script>'\{{a}}'</script>`, false, ":1:10: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, `<script>"\{{a}}"</script>`, false, ":1:10: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, `<script>'\{% if a %}{% end %}'</script>`, false, ":1:10: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, `<script>'\{# c #}'</script>`, false, ":1:10: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, `<script>'\\\{{a}}'</script>`, false, ":1:12: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, `<style>'\{{a}}'</style>`, false, ":1:9: syntax error: unfinished escape sequence in CSS string"},
	{ast.FormatHTML, `<script type="application/ld+json">"\{{a}}"</script>`, false, ":1:37: syntax error: unfinished escape sequence in JSON string"},
	{ast.FormatJS, `'\{{a}}'`, false, ":1:2: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatCSS, `'\{{a}}'`, false, ":1:2: syntax error: unfinished escape sequence in CSS string"},
	{ast.FormatJSON, `"\{{a}}"`, false, ":1:2: syntax error: unfinished escape sequence in JSON string"},
	{ast.FormatHTML, "<script>`\\{{a}}`</script>", false, ":1:10: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, "<script>/\\{{a}}/</script>", false, ":1:10: syntax error: unfinished escape sequence in JavaScript regular expression"},
	{ast.FormatHTML, "<script>`${% if a %}{b}{% end %}`</script>", false, ":1:10: syntax error: unexpected show, statement or comment after $ in JavaScript template literal (write \\$ for a literal $)"},
	{ast.FormatHTML, "<script>`${{a}}`</script>", false, ":1:10: syntax error: unexpected show, statement or comment after $ in JavaScript template literal (write \\$ for a literal $)"},
	{ast.FormatHTML, "<script>`${# c #}`</script>", false, ":1:10: syntax error: unexpected show, statement or comment after $ in JavaScript template literal (write \\$ for a literal $)"},
	{ast.FormatHTML, `<script>'\\{{a}}'</script>`, false, ""},
	{ast.FormatHTML, `<script>'\{a}'</script>`, false, ""},
	{ast.FormatHTML, `<script>\{{a}}</script>`, false, ""},
	{ast.FormatHTML, `<script>'\{{a}}'</script>`, true, ""},
}

func TestLexerStringEscapeErrors(t *testing.T) {
	for _, test := range stringEscapeErrorTests {
		lex := scanTemplate([]byte(test.src), test.format, test.noParseShow)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

var blockContextTests = []struct {
	src string
	err string
}{
	{"<script>const r = {% if a %}'Admin: {% else %}'User: {% end %}' + {{ v }};</script>", ""},
	{"<script>var b = {% if c %}1{% else %}2{% end %} / 2;</script>", ""},
	{"<script>var b = {% if c %}1{% end %};</script>", ""},
	{"<a href=\"{% if c %}/b{% else %}/c{% end %}\">d</a>", ""},
	{"<script>[{% for x in xs %}{{ x }}, {% end %}]</script>", ""},
	{"{% for x in xs %}{{ x }}{% else %}none{% end %}", ""},
	{"<script>{% switch a %}{% case 1 %}'b'{% case 2 %}\"c\"{% default %}d{% end %}</script>", ""},
	{"<script>{% for x in xs %}{% if x %}{% break %}{% end %}'b'{% end %}</script>", ""},
	{"<script>{% for x in xs %}(/b/).test(x);{% end %}</script>", ""},
	{"<script>{% switch a %}{% case 1 %}{{ v }}{% fallthrough %}{% case 2 %}, 1{% end %}</script>", ""},
	{"<script>{% select %}{% case <-ch %}'b{% end %}'</script>", ""},
	{"<script>var n = '{% for x in xs %}{{ x }}{% end %}' / 2;</script>", ""},
	{"<script>var n = /{% for x in xs %}{{ x }}{% end %}/ / 2;</script>", ""},
	{"<script>var n = `{% for x in xs %}{{ x }}{% end %}` / 2;</script>", ""},
	{"<script>var n = '{% for x in xs %}{{ x }}{% end %}'-->0;</script>", ""},
	{"<script {% if a %}type=\"module\"{% end %}>{{ v }}</script>", ""},
	{"<script {% if a %}defer{% end %}>{{ v }}</script>", ""},
	{"<script {% if a %}type=\"text/plain{% else %}type=\"module{% end %}\">{{ v }}</script>", ""},
	{"{% if a %}<a{% else %}<span{% end %} class=\"b\">c</a>", ""},
	{"<script {% if a %}type=\"text/plain\"{% end %}>{{ v }}</script>", ":1:39: syntax error: if branches end in different contexts"},
	{"<script {% if a %}type=\"text/plain\"{% else %}type=\"module\"{% end %}>{{ v }}</script>", ":1:62: syntax error: if branches end in different contexts"},
	{"<script {% for x in xs %}type=\"text/plain\" {% end %}>{{ v }}</script>", ":1:47: syntax error: for branches end in different contexts"},
	{"<script>{% if a %}{% show itea; using %}b{% end using %}{% end %} {{ v }}</script>", ""},
	{"<script>{% if a %}{% show itea; using %}b{% end using %}\"{% end %} {{ v }}</script>", ":1:61: syntax error: if branches end in different contexts"},
	{"{% macro M %}<div>{% end %}", ""},
	{"{% macro M js %}var b = 1;{% end %}", ""},
	{"<script>{% show itea; using %}b{% end %}</script>", ""},
	{"{% macro M %}<script>{% end %}", ":1:25: syntax error: macro body ends in a different context"},
	{"{% macro M js %}`{% end %}", ":1:21: syntax error: macro body ends in a different context"},
	{"<script>{% show itea; using %}`{% end %}</script>", ":1:35: syntax error: using body ends in a different context"},
	{"<script>`${ {% show itea; using %}}{% end %} }`</script>", ":1:39: syntax error: using body ends in a different context"},
	{"<script>var r = {% show itea; using %}/'/{% end %};</script>", ""},
	{"<script>{% show itea; using html %}<b>{% end %}</script>", ""},
	{"<script>var r = {% show itea; using %}/'/.test(a) + '{% end %}';</script>", ":1:57: syntax error: using body ends in a different context"},
	{"{% macro Open(c string) %}<div class=\"{{ c }}\" {% end %}", ":1:51: syntax error: macro body ends in a different context"},
	{"{% macro M using %}b{% end %}{% end %}", ""},
	{"{% show itea; using; using %}b{% end %}{% end %}", ""},
	{"<script>var r = {% show itea\nusing %}/'/{% end %};</script>", ""},
	{"<script>var r = 1 {% show itea\nusing %}/ b + '/'+'{% end %}';</script>", ":2:23: syntax error: using body ends in a different context"},
	{"<script>{% for x in xs %}{%% if x { break } %%}b;{% end %}</script>", ""},
	{"{% macro M js %}a{% return %}b{% end %}", ""},
	{"{% macro M js %}a{%% return %%}b{% end %}", ""},
	{"<script>{% for x in xs %}'{%% if x { break } %%}'{% end %}</script>", ":1:53: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{%% if x { continue } %%}'{% end %}</script>", ":1:56: syntax error: for branches end in different contexts"},
	{"{% macro M js %}'{% return %}'{% end %}", ":1:21: syntax error: macro body ends in a different context"},
	{"{% macro M js %}'{%% return %%}'{% end %}", ":1:22: syntax error: macro body ends in a different context"},
	{"<script>{% for x in xs %}'{%% for i := 0; i < 1; i++ { break } %%}'{% end %}</script>", ""},
	{"<script>{% for x in xs %}'{%% for _, y := range []int{1, 2} { if y > 0 { continue } } %%}'{% end %}</script>", ""},
	{"<script>{% for x in xs %}'{%% for f := func() {}; ; { break } %%}'{% end %}</script>", ""},
	{"<script>{% for x in xs %}'{%% switch x { case 1: break } %%}'{% end %}</script>", ""},
	{"<script>{% for x in xs %}'{%% select { default: break } %%}'{% end %}</script>", ""},
	{"{% macro M js %}'{%% f := func() { return }; f() %%}'{% end %}", ""},
	{"{% macro M js %}'{%% f := func() interface{} { return nil }; f() %%}'{% end %}", ""},
	{"<script>{% for x in xs %}'{%% for {}; if x { break } %%}'{% end %}</script>", ":1:61: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{%% for {}\nif x { break } %%}'{% end %}</script>", ":2:23: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{%% for range ys {} else { break } %%}'{% end %}</script>", ":1:69: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{%% switch x { case 1: continue } %%}'{% end %}</script>", ":1:68: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{%% var f func(); if x { break } %%}'{% end %}</script>", ":1:67: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{%% if func() bool { return true }() { break } %%}'{% end %}</script>", ":1:81: syntax error: for branches end in different contexts"},
	{"<script>{% L: for x in xs %}'{%% for { break L } %%}'{% end %}</script>", ":1:57: syntax error: for branches end in different contexts"},
	{"<script>{% L: for x in xs %}'{%% for { break \r L } %%}'{% end %}</script>", ":1:59: syntax error: for branches end in different contexts"},
	{"{% macro M js %}'{%% for { return } %%}'{% end %}", ":1:28: syntax error: macro body ends in a different context"},
	{"<script>var a = {% show itea; using %}1 +{% if b %}{% return %}{% end %} 2{% end %};</script>", ""},
	{"<script>var a = {% show itea; using %}1 +{% if b %}{% return %}{% end %} 2{% end %} /'/.test(b);</script>", ":1:85: syntax error: '/' could start a division or a regular expression"},
	{"<script>{% L: for _, x := range xs %}{% for _, y := range ys %}{% break L %}{% end %}{% end %}</script>", ""},
	{"<script>{% x := 1 %}{{ v }}</script>", ""},
	{"<script>{% L: for _, v := range es %}`{% end %}{{ v }}</script>", ":1:42: syntax error: for branches end in different contexts"},
	{"<script>{% L: switch a %}{% case 1 %}'{% case 2 %}{% end %}</script>", ":1:54: syntax error: switch branches end in different contexts"},
	{"<script>{% L: for _, x := range xs %}'{% for _, y := range ys %}{% break L %}{% end %}'{% end %}</script>", ":1:91: syntax error: for branches end in different contexts"},
	{"<script>{% if a %}{% L: for _, x := range xs %}{% end %}'{% else %}{% end %}</script>", ":1:71: syntax error: if branches end in different contexts"},
	{"<script>var s = ` {% L: for _, v := range xs %}`{% switch %}{% case true %}`{% break L %}`{% end %}`{% end %}{{ v }}`;</script>", ":1:94: syntax error: switch branches end in different contexts"},
	{"<script>var s = ` {% L: for i := 0; i < 2; i++ %}`{% for j := 0; j < 2; j++ %}`{% break L %}`{% end %}`{% end %}{{ v }}`;</script>", ":1:97: syntax error: for branches end in different contexts"},
	{"<script>{% L /* c */ : for _, v := range es %}`\n{% end %}{{ v }}</script>", ":2:4: syntax error: for branches end in different contexts"},
	{"<script>{% L: for _, x := range xs %}'{% for _, y := range ys %}{% break /* c */ L %}{% end %}'\n{% end %}</script>", ":2:4: syntax error: for branches end in different contexts"},
	{"<script>{% for _, s := range ss %}{% for _, b := range es %}{% else %}{% continue %}{% end %}{% end %}</script>", ""},
	{"<script>var a = [{% for _, s := range ss %}'{{ v }}{% for _, b := range es %}{% else %}{% continue %}{% end %}',{% end %}0];</script>", ":1:116: syntax error: for branches end in different contexts"},
	{"<script>var a = [{% for _, s := range ss %}'{{ v }}{% for _, b := range es %}{% else %}{% break %}{% end %}',{% end %}0];</script>", ":1:113: syntax error: for branches end in different contexts"},
	{"<script>{% if a %}'{% end %} {{ v }}</script>", ":1:23: syntax error: if branches end in different contexts"},
	{"<script>{% if a %}'b{% else %}\"c{% end %}</script>", ":1:36: syntax error: if branches end in different contexts"},
	{"<script>{% if a %}{% else if b %}'{% else %}{% end %}</script>", ":1:38: syntax error: if branches end in different contexts"},
	{"<script>{% for x in xs %}'{% end %}</script>", ":1:30: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{% else %}{% end %}</script>", ":1:40: syntax error: for branches end in different contexts"},
	{"<script>{% for x in xs %}'{% if x %}{% break %}{% end %}'{% end %}</script>", ":1:61: syntax error: for branches end in different contexts"},
	{"<script>{% switch a %}{% case 1 %}'{% case 2 %}{% end %}</script>", ":1:51: syntax error: switch branches end in different contexts"},
	{"<script>{% switch a %}{% case 1 %}'{% fallthrough %}{% case 2 %}'{% end %}</script>", ":1:39: syntax error: switch branches end in different contexts"},
	{"<script>{% if a %}<!--{% end %}</script>", ":1:26: syntax error: if branches end in different contexts"},
	{"<script>var b = {% if c %}1{% else %}({% end %}/d/;</script>", ":1:48: syntax error: '/' could start a division or a regular expression"},
	{"<script>var a = {%% show v %%};</script>", ""},
	{"<script>var a = {%% show v %%} / 2;</script>", ":1:32: syntax error: '/' could start a division or a regular expression"},
	{"<script>{% if c %}b{% end %}--> d</script>", ":1:29: syntax error: '-->' could start a comment or be an operator"},
	{"<script>var a = 1;{% for x in xs %}/'/.test(x) + '{{ v }}'; a{% end %}</script>", ":1:36: syntax error: '/' could start a division or a regular expression"},
	{"<script>{% for x in xs %}--> b\n{% end %}</script>", ":1:26: syntax error: '-->' could start a comment or be an operator"},
	{"<script>{% switch a %}{% case 1 %}b{% fallthrough %}{% case 2 %}/c/{% end %}</script>", ":1:65: syntax error: '/' could start a division or a regular expression"},
}

func TestLexerBlockContexts(t *testing.T) {
	for _, test := range blockContextTests {
		lex := scanTemplate([]byte(test.src), ast.FormatHTML, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// rawTests contain sources with raw statements. The content of a raw
// statement is rendered as is, so it is scanned as text.
var rawTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script>{% raw %}var a = \"{{ b }}\";{% end raw %}var c = {{ d }};</script>", ""},
	{ast.FormatHTML, "{% raw %}<a href=\"{{ b }}\">c</a>{% end raw %}<a href=\"{{ d }}\">e</a>", ""},
	{ast.FormatHTML, "{% raw %}<script>{% end raw %}var a = {{ b }};</script>", ""},
	{ast.FormatHTML, "{% raw code %}{# a #} {% end raw %} #}{% end raw code %}{{ b }}", ""},
	{ast.FormatHTML, "{% raw %}<![CDATA[{% end raw %}{{ a }}]]>", ""},
	{ast.FormatMarkdown, "{% raw %}\n    {{ a }}\n{% end raw %}{{ b }}", ""},
	{ast.FormatMarkdown, "{% raw %}\n    {{ a }}{% end raw %}{{ b }}", ""},
	{ast.FormatMarkdown, "{% raw %}<script>a</script>{% end raw %}{{ b }}", ""},
	{ast.FormatMarkdown, "<script>{% raw %}var a = 1;{% end raw %}</script>{{ b }}", ""},
	{ast.FormatMarkdown, "{% raw %}https://a{% end raw %}{{ b }}", ""},
	{ast.FormatJS, "{% raw %}var a = `${ {% end raw %}{{ b }} }`;", ""},
	{ast.FormatHTML, "<script>{% raw %}var a = \"{% end raw %}\"; var b = {{ c }}; // \"</script>", ":1:27: syntax error: raw content cannot end in JavaScript string"},
	{ast.FormatHTML, "{% raw %}<a href=\"{% end raw %}{{ b }}\">c</a>", ":1:19: syntax error: raw content cannot end in quoted attribute"},
	{ast.FormatHTML, "{% raw %}<div {% end raw %}>", ":1:15: syntax error: raw content cannot end in tag"},
	{ast.FormatHTML, "<script>{% raw %}var a = /{% end raw %}/;</script>", ":1:27: syntax error: raw content cannot end in JavaScript regular expression"},
	{ast.FormatHTML, "<script>{% raw %}var a = `{% end raw %}`;</script>", ":1:27: syntax error: raw content cannot end in JavaScript string"},
	{ast.FormatHTML, "<script>{% raw %}var a = `${% end raw %}{b}`;</script>", ":1:27: syntax error: unexpected show, statement or comment after $ in JavaScript template literal (write \\$ for a literal $)"},
	{ast.FormatHTML, "<script>{% raw %}var a = '\\{% end raw %}';</script>", ":1:27: syntax error: unfinished escape sequence in JavaScript string"},
	{ast.FormatHTML, "<script>{% raw %}</scr{% end raw %}ipt>", ":1:18: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>{% raw %}<{% end raw %}/script>", ":1:18: syntax error: '<' followed by a statement or comment could start a script end tag"},
	{ast.FormatCSS, "{% raw %}a { content: \"{% end raw %}\" }", ":1:24: syntax error: raw content cannot end in CSS string"},
	{ast.FormatJS, "{% raw %}var a = '{% end raw %}';", ":1:19: syntax error: raw content cannot end in JavaScript string"},
	{ast.FormatHTML, "<script>{% raw %}'{% end raw %}", ":1:19: syntax error: raw content cannot end in JavaScript string"},
	{ast.FormatMarkdown, "Example: `{% raw %}<a href=\"{% end raw %}` and {{ b }}", ":1:29: syntax error: raw content cannot end in quoted attribute"},
	{ast.FormatMarkdown, "-     {% raw %}<script>{% end raw %} and {{ b }}", ":1:24: syntax error: raw content cannot end in JavaScript"},
	{ast.FormatMarkdown, "Example: `{% raw %}<script>{% end raw %}` and {{ b }}", ":1:20: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "{% raw %}\n```html\n<script>\n{% end raw %}```\n{{ b }}", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% raw %}<style>{% end raw %}", ":1:17: syntax error: raw content cannot end in CSS"},
	{ast.FormatMarkdown, "{% raw %}a\\{% end raw %}{{ b }}", ":1:11: syntax error: unfinished escape sequence in Markdown"},
}

func TestLexerRaw(t *testing.T) {
	for _, test := range rawTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// regExpClassTests contain sources with a '^' in a class of a regular
// expression. If it follows only shows, statements or comments after the
// '[', and they render nothing, it would negate the class.
var regExpClassTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script>/[{{ v }}^]/</script>", ":1:18: syntax error: '^' could negate the class (write \\^ for a literal ^)"},
	{ast.FormatHTML, "<script>/[{# c #}^]/</script>", ":1:18: syntax error: '^' could negate the class (write \\^ for a literal ^)"},
	{ast.FormatHTML, "<script>/[{% if a %}x{% end %}^]/</script>", ":1:31: syntax error: '^' could negate the class (write \\^ for a literal ^)"},
	{ast.FormatHTML, "<script>/[a][{{ v }}^]/v</script>", ":1:21: syntax error: '^' could negate the class (write \\^ for a literal ^)"},
	{ast.FormatJS, "/[{{ v }}^]/", ":1:10: syntax error: '^' could negate the class (write \\^ for a literal ^)"},
	{ast.FormatHTML, "<script>/[{% if a %}x{% else %}y{% end %}^]/</script>", ""},
	{ast.FormatHTML, "<script>/[^{{ v }}]/</script>", ""},
	{ast.FormatHTML, "<script>/[{{ v }}\\^]/</script>", ""},
	{ast.FormatHTML, "<script>/[a{{ v }}^]/</script>", ""},
	{ast.FormatHTML, "<script>/[{{ v }}]^/</script>", ""},
	{ast.FormatHTML, "<script>/[{{ v }}][^a]/</script>", ""},
	{ast.FormatHTML, "<script>/[{{ v }}a]/.test(b); /^c/.test(d);</script>", ""},
}

func TestLexerRegExpClass(t *testing.T) {
	for _, test := range regExpClassTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// closingBraceTests contain sources with a '/' after a '}' that can end a
// block, after which '/' starts a regular expression, or an expression, after
// which '/' is a division.
var closingBraceTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script>var x = {}/\"/; var y = {{ v }};//\"</script>", ":1:19: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatJS, "var x = {}/\"/; var y = {{ v }};//\"", ":1:11: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var f = function() {}\n/\"/; var s = {{ v }}; // \"\n</script>", ":2:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var o = {a: 1}\n/\"/.test(b);</script>", ":2:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var C = class {}\n/'/;</script>", ":2:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>if (a) { b() }\n/c/.test(d);</script>", ":2:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{} /* c */ /d/</script>", ":1:20: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{}\n// c\n/d/</script>", ":3:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{} /b/</script>", ":1:12: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{} /b/</script>", ":1:12: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{}<!-- c\n/b/</script>", ":2:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{}{# c #}/b/</script>", ":1:18: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{}{%% x := 1 %%}/b/</script>", ":1:25: syntax error: '/' could start a division or a regular expression"},
	// The '{' after "${" opens an object literal, so the '/' is a division,
	// but in a substitution a '}' can also end a block, as in the next
	// source, and the '/' is reported by prudence.
	{ast.FormatHTML, "<script>`${ {b: 1} / 2 }`</script>", ":1:20: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>`${ (() => { if (a) {} /b/.test(c) })() }`</script>", ":1:32: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>`${ `${ {} / 2 }` }`</script>", ":1:20: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{% if a %}{}{% else %}b{% end %}/c/</script>", ":1:41: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{}{% if a %}{% end %}/b/</script>", ":1:30: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{% for x in xs %}{}{% end %}/b/</script>", ":1:37: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatMarkdown, "<script>{}/b/</script>", ":1:11: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>if (a) { b() } // c\n</script>", ""},
	{ast.FormatHTML, "<script>if (a) { b() } /* c */ d / 2;</script>", ""},
	{ast.FormatHTML, "<script>if (a) { b() }\nc = /d/;</script>", ""},
	{ast.FormatHTML, "<script>if (a) { b() } (/c/).test(d);</script>", ""},
	{ast.FormatHTML, "<script>var o = ({a: 1}) / 2;</script>", ""},
	{ast.FormatHTML, "<script>var a = {}{{ v }} / 2;</script>", ""},
	{ast.FormatHTML, "<script>var a = {}{% show v %} / 2;</script>", ""},
	{ast.FormatHTML, "<script>`${a}` / 2;</script>", ""},
	{ast.FormatHTML, "<script>`${ {b: 1} }` / 2;</script>", ""},
	{ast.FormatHTML, "<script>`${ `${ {} }` / 2 }`</script>", ""},
}

// parenTests contain sources with a '/' after a ')', which is a division,
// unless the ')' closes the condition of an if, while, for or with
// statement, and after the keywords await, yield and of, which can also be
// identifiers.
var parenTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script>if (a) /\"/.test(b); var s = {{ v }}; // \"</script>", ""},
	{ast.FormatHTML, "<script>var a = f({% if b %}g({% end %}c{% if b %}){% end %}) / 2;</script>", ""},
	{ast.FormatHTML, "<script>if ({% if b %}c{% else %}d{% end %}) /e/.test(f);</script>", ""},
	{ast.FormatHTML, "<script>var a = b.await / c.yield / d.of / 2;</script>", ""},
	{ast.FormatHTML, "<script>async function f() { await /a/.test(b); }</script>", ":1:36: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>function* f() { yield /a/; }</script>", ":1:31: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var await = 1; var a = await / 2;</script>", ":1:38: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>for (const m of /a/g.exec(b)) {}</script>", ":1:25: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>for await (const a of b) /\"/.test(a); var s = {{ v }}; // \"</script>", ""},
	{ast.FormatHTML, "<script>async function f() { return await (a) / 2 + '{{ v }}'; }</script>", ""},
	{ast.FormatJS, "await\n/a/", ":2:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{% if b %}if {% else %}f{% end %}(a) /c/.test(d);</script>", ":1:46: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{% if b %}if ({% else %}f({% end %}a) /c/.test(d);</script>", ":1:47: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>if ({% if b %}f({% end %}a) /c/.test(d);</script>", ":1:37: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var a = [{% for p in ps %}({{ p }} + 1) / 2, {% end %}];</script>", ""},
	{ast.FormatHTML, "<script>if ({% for x in xs %}a) /'/; s = '{{ v }}'; f({% end %}0)) {} //'</script>", ":1:33: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>if {% for x in xs %}(a) /'/; s = '{{ v }}'; f{% end %}(0) {} //'</script>", ":1:33: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>f({% for x in xs %}a) /'/; s = {{ v }}; //'\nif ({% end %}1);</script>", ":1:31: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{% for x in xs %}(a) /'/; s = {{ v }}; //'\nif{% end %} (1);</script>", ":2:6: syntax error: for branches end in different contexts"},
	{ast.FormatHTML, "<script>{% for x in xs %} if (a) /'/; s = {{ v }}; //'\no.{% end %}x;</script>", ":2:6: syntax error: for branches end in different contexts"},
	{ast.FormatHTML, "<script>{% for x in xs %}if (a) /'/; s = {{ v }}; //'\nx{% end %};</script>", ":1:33: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var s = ''{% for x in xs %} + a.b{% end %} / 2;</script>", ""},
	{ast.FormatHTML, "<script>{% for x in xs %} if (a) /'/; s = {{ v }}; //'\nif{% if b %}{% continue %}{% end %} (1);{% end %}</script>", ":2:16: syntax error: for branches end in different contexts"},
	{ast.FormatHTML, "<script>f(g({% for x in xs %}{% if c %}){% end %}x) /'/; s = '{{ v }}'; if ({% end %}0)));</script>", ":1:53: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>x{# c #}if (a) /'/; s = '{{ v }}'; //'</script>", ":1:24: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>x{% if b %}{% end %}if (a) /'/; s = '{{ v }}'; //'</script>", ":1:36: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>i{# c #}f (a) /'/; s = '{{ v }}'; //'</script>", ":1:23: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>{% for x in xs %}if (a) /'/; s = '{{ v }}'; x{% end %}//'</script>", ":1:33: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var a = 1{# c #}.\ntypeof /'/; s = {{ v }}; //'</script>", ":2:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var a = x{# c #}1.\ntypeof /'/; s = {{ v }}; //'</script>", ":2:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var a = obj.prop{% if b %}A{% end %} / 2;</script>", ""},
	{ast.FormatHTML, "<script>var a = x{# c #}z / 2;</script>", ""},
	{ast.FormatHTML, "<script>if ({% for x in xs %}f({% end %}a))) /'/; s = {{ v }}; //'</script>", ":1:46: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>if (f(g({% for x in xs %}a), {% end %}0) /'/; s = {{ v }}; //'</script>", ":1:50: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var a = [{% for x in xs %}f(x), {% end %}0];</script>", ""},
	{ast.FormatHTML, "<script>\n{% for y in ys %}\nif (a) /'/; s = '{{ v }}'; //'\nx{% end %}</script>", ":3:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n  {% for y in ys %} \t\r\nif (a) /'/; s = '{{ v }}'; //'\nx{% end %}</script>", ":3:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n{% for y in ys %}\n{% _ = y %}\nif (a) /'/; s = '{{ v }}'; //'\nx{% end %}</script>", ":4:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n{% for y in ys %}\n{# c #}\nif (a) /'/; s = '{{ v }}'; //'\nx{% end %}</script>", ":4:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n{% if true &&\ntrue %}{% for y in ys %}\nif (a) /'/; s = '{{ v }}'; //'\nx{% end %}{% end %}</script>", ":4:8: syntax error: '/' could start a division or a regular expression"},
	// The spaces at the beginning of the body of a for statement are
	// considered cut also if the statement is not alone in its line.
	{ast.FormatHTML, "<script>{% for y in ys %}\nif (a) /'/; s = '{{ v }}'; //'\nx{% end %}</script>", ":2:8: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n{% for y in ys %}\n  if (a) /'/; s = '{{ v }}'; //'\nx{% end %}</script>", ""},
	{ast.FormatHTML, "<script>b = this.#{# c #}if (c) /'/;</script>", ":1:37: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "<script>var a = 1{# c #}. /'/; s = {{ v }}; //'</script>", ":1:27: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>var y = 1;\n{% for x in xs %}\n--> 0; y{% end %}</script>", ":3:1: syntax error: '-->' could start a comment or be an operator"},
	{ast.FormatHTML, "<script>var y = 1;{% for x in xs %}\n  --> 0\n{% end %}</script>", ":2:3: syntax error: '-->' could start a comment or be an operator"},
	{ast.FormatHTML, "<script>{% for x in xs %}a){% end %} /b/</script>", ":1:38: syntax error: '/' could start a division or a regular expression"},
	// A number that ends with a decimal point before a statement or comment
	// can continue after it, as in "1.1.else", where else is a property name.
	{ast.FormatHTML, "<script>x = 1.{# c #}1.else / \"/\"; s = {{ v }}; //\"</script>", ":1:29: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>x = 1.{% if c %}1.{% end %}else / \"/\"; s = {{ v }}; //\"</script>", ":1:41: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>x = 1.{% if c %}{% end %}1.else / \"/\"; s = {{ v }}; //\"</script>", ":1:41: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>x = 1.{# c #}5 / 2;</script>", ""},
	{ast.FormatHTML, "<script>f(...{# c #}typeof /a/);</script>", ""},
	// The parser cuts the newline after an else, default or end statement
	// alone in its line, so the text after it can continue the text before
	// the block, at the end of another branch, or before a break or continue
	// statement, as in "aelse".
	{ast.FormatHTML, "<script>\n{% for x in xs %}\nx = a{% if c %}{% break %}{% end %}\n{% end %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n</script>", ":6:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n{% for x in xs %}\nx = a{% if c %}{% continue %}{% end %}\n{% end %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n</script>", ":6:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% end %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n</script>", ":6:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% else %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n{% end %}</script>", ":6:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% for x in xs %}\nb\n{% else %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n{% end %}</script>", ":6:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% switch n %}\n{% case 1 %}\nb\n{% default %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n{% end %}</script>", ":7:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatJS, "x = a{% macro M %}\nb\n{% end %}\nelse\n/\"/.test(b); s = {{ v }}; //\"", ":5:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% end %}\n--> 0</script>", ":5:1: syntax error: '-->' could start a comment or be an operator"},
	{ast.FormatHTML, "<script>\n{% if c %}\nx = 1;\n{% end %}\nreturn /a/.test(b);</script>", ""},
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% end %}\n  else /\"/; s = '{{ v }}'; //\"</script>", ""},
	{ast.FormatHTML, "<script>\nvar a = 1;\n{% if c %}\nb()\n{% end %}\n--> 0</script>", ""},
}

func TestLexerParens(t *testing.T) {
	for _, test := range parenTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// continuedTextTests contain sources in which the text after a show,
// statement or comment can continue the text before it, as the digits of a
// number or after a newline that the parser cuts, and the contexts of their
// shows, or the expected error.
var continuedTextTests = []struct {
	format ast.Format
	src    string
	ctxs   []ast.Context
	err    string
}{
	// The digits after a '.' that starts a number, as in ".1", are not
	// followed by a decimal point.
	{ast.FormatHTML, "<script>x = .{# c #}1.else / \"/\"; s = {{ v }}; //\"</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>x = .{% if c %}{% end %}1.else / \"/\"; s = {{ v }}; //\"</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>x = [.{# c #}5.in / \"/\"]; s = {{ v }}; //\"</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>x = y?.{# c #}5.in / \"/\" : 0; s = {{ v }}; //\"</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>x = .{% if c %}\n{% end %}\n5.in / \"/\"; s = {{ v }}; //\"</script>", []ast.Context{ast.ContextJS}, ""},
	// A line comment or regular expression continues after the newline cut
	// after an else, default or end statement alone in its line.
	{ast.FormatHTML, "<script>\n// x{% if c %}\n{% else %}\n\"\n{% end %}\ns = {{ v }};\n</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>\n// x{% if c %}\n{% else %}  \n'\n{% end %}\ns = {{ v }};</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>\n// x{% switch n %}\n{% default %}\n`\n`\n{% end %}\nvar t = `{{ v }}`; //`\n</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatJS, "// x{% macro M %}\n{% end %}\n`\ns = {{ v }};\n//`", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>x = /a{% if c %}/;\n{% else %}\n\"/; s = {{ v }}; //\"\n{% end %}</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>\n// x{% if c %}\n{% else %}\n`\n`\n{% end %}\nvar t = `{{ v }}`; //`\n</script>", nil, ":6:4: syntax error: if branches end in different contexts"},
	// The parser does not cut the newline after a case statement, or after
	// a statement that is not alone in its line.
	{ast.FormatHTML, "<script>\nx = a{% switch n %}\n{% case 1 %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n{% end %}</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>\nx = a{% if c %}{% end %}\n{% if d %}{% end %}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n</script>", []ast.Context{ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>\n// built for {% if c %}admin{% else %}user{% end %}\nvar t = `{{ v }}`;\n</script>", []ast.Context{ast.ContextJSString}, ""},
	{ast.FormatHTML, "<script>\nvar a = 1; // {% if c %}x{% end %}\nvar t = `{{ v }}`;\n</script>", []ast.Context{ast.ContextJSString}, ""},
	{ast.FormatHTML, "<script>// Items:{% for x in xs %}\n// - {{ x }}{% end %}\nvar t = `{{ v }}`;</script>", []ast.Context{ast.ContextJS, ast.ContextJSString}, ""},
	// The parser places a comment in the line in which it ends, and cuts
	// the newline after a comment alone in its line.
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% end %}{# k\nk #}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n</script>", nil, ":7:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% else %}{# k\nk #}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n{% end %}</script>", nil, ":7:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\nx = a{% if c %}\nb\n{% end %}{# k\nk #}{# j\nj #}\nelse\n/\"/.test(b); s = {{ v }}; //\"\n</script>", nil, ":8:1: syntax error: '/' could start a division or a regular expression"},
	{ast.FormatHTML, "<script>\n// x{% if c %}\n{% else %}{# a\nb #}\n`\n{% end %}\ns = `{{ v }}`; //`\n</script>", []ast.Context{ast.ContextJSString}, ""},
	{ast.FormatHTML, "<script>\n// x{% if c %}\n{# a\nb #}{% else %}\n`\n{% end %}\ns = `{{ v }}`; //`\n</script>", nil, ":6:4: syntax error: if branches end in different contexts"},
	{ast.FormatHTML, "<script>x = /a{% if c %}/;\n{% else %}\n{# c #}\n\"/; s = {{ v }}; //\"\n{% end %}</script>", []ast.Context{ast.ContextJS}, ""},
	// After a cut newline, it is not known whether the parser cuts the
	// newline after another show or statement alone in its line.
	{ast.FormatHTML, "<script>\n// x{% if c %}\n{% else %}\n{% if d %}\n{% end %}\n'\n{% end %}\ns = {{ v }};</script>", nil, ":4:11: syntax error: JavaScript comment could continue on the next line"},
	{ast.FormatHTML, "<script>x = /a{% if c %}/;\n{% else %}\n{% var y = 1 %}\n\"/; s = {{ v }}; //\"\n{% end %}</script>", nil, ":3:16: syntax error: JavaScript regular expression could continue on the next line"},
}

func TestLexerContinuedText(t *testing.T) {
	for _, test := range continuedTextTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		var ctxs []ast.Context
		for tok := range lex.Tokens() {
			if tok.typ == tokenLeftBraces {
				ctxs = append(ctxs, tok.ctx)
			}
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		} else if err == "" && !reflect.DeepEqual(ctxs, test.ctxs) {
			t.Errorf("source: %q, expecting contexts %v, got %v", test.src, test.ctxs, ctxs)
		}
	}
}

// typedBodyTests contain sources with the body of a macro or using statement
// with a type, and the contexts of their shows, or the expected error.
//
// In a body with html or markdown type, the scan returns to the context of
// the type at the end of a tag and of a script or style element, also in a
// file of another format. A js, css or json body is scanned as the content of
// a script or style element of the content that encloses it, so the end tag
// of the element is recognized in it as it is outside the body.
var typedBodyTests = []struct {
	format ast.Format
	src    string
	ctxs   []ast.Context
	err    string
}{
	{ast.FormatMarkdown, "{% macro M html %}<p>{{ v }}</p>{% end %}{{ v }}", []ast.Context{ast.ContextHTML, ast.ContextMarkdown}, ""},
	{ast.FormatJS, "{% macro M html %}<p>{{ v }}</p>{% end %}{{ v }}", []ast.Context{ast.ContextHTML, ast.ContextJS}, ""},
	{ast.FormatCSS, "{% macro M html %}<p>{{ v }}</p>{% end %}{{ v }}", []ast.Context{ast.ContextHTML, ast.ContextCSS}, ""},
	{ast.FormatText, "{% macro M html %}<p>{{ v }}</p>{% end %}{{ v }}", []ast.Context{ast.ContextHTML, ast.ContextText}, ""},
	{ast.FormatHTML, "{% macro M markdown %}<p>{{ v }}</p>\n\n    x {{ v }}{% end %}{{ v }}", []ast.Context{ast.ContextMarkdown, ast.ContextSpacesCodeBlock, ast.ContextHTML}, ""},
	{ast.FormatJS, "{% macro M html %}<script>a = {{ v }}</script>{{ v }}{% end %}{{ v }}", []ast.Context{ast.ContextJS, ast.ContextHTML, ast.ContextJS}, ""},
	{ast.FormatMarkdown, "{% macro M html %}<style>a { b: {{ v }} }</style>{{ v }}{% end %}{{ v }}", []ast.Context{ast.ContextCSS, ast.ContextHTML, ast.ContextMarkdown}, ""},
	{ast.FormatMarkdown, "{% var x = itea; using html %}\n<div>\n  <img src=\"{{ v }}\">\n</div>\n{% end %}{{ x }}", []ast.Context{ast.ContextQuotedAttr, ast.ContextMarkdown}, ""},
	{ast.FormatMarkdown, "{% macro M html %}<script>a{% end %}", nil, ":1:31: syntax error: macro body ends in a different context"},
	{ast.FormatMarkdown, "{% macro M html %}<p{% end %}", nil, ":1:24: syntax error: macro body ends in a different context"},
	// A js, css or json body in HTML or Markdown content.
	{ast.FormatHTML, "{% macro M js %}var s = \"</script><a title={{ v }}>\";{% end %}", nil, ":1:26: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "{% var x = itea; using js %}var s = \"</script><a title={{ v }}>\";{% end %}", nil, ":1:38: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "{% macro M css %}a { content: \"</style><a title={{ v }}>\" }{% end %}", nil, ":1:63: syntax error: macro body ends in a different context"},
	{ast.FormatHTML, "{% macro M json %}{\"a\": \"</script><a title={{ v }}>\"}{% end %}", nil, ":1:57: syntax error: macro body ends in a different context"},
	{ast.FormatMarkdown, "{% macro M js %}var s = \"</script><a title={{ v }}>\";{% end %}", nil, ":1:26: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "{% macro M js %}a = 1;</script><b title={{ v }}>x</b><script>c = {{ v }};{% end %}", []ast.Context{ast.ContextUnquotedAttr, ast.ContextJS}, ""},
	{ast.FormatJS, "{% macro M js %}var s = \"</script>\"; a = {{ v }};{% end %}{{ v }}", []ast.Context{ast.ContextJS, ast.ContextJS}, ""},
	{ast.FormatHTML, "<script>{% show itea; using js %}var a = 1;{% end %}</script><p title={{ v }}>{{ v }}</p><script>var z = {{ v }};</script>", []ast.Context{ast.ContextUnquotedAttr, ast.ContextHTML, ast.ContextJS}, ""},
	{ast.FormatHTML, "<style>{% show itea; using css %}a { color: red }{% end %}</style><p title={{ v }}>{{ v }}</p>", []ast.Context{ast.ContextUnquotedAttr, ast.ContextHTML}, ""},
	{ast.FormatHTML, "<script type=\"application/ld+json\">{% show itea; using json %}{\"a\": 1}{% end %}</script><p title={{ v }}>{{ v }}</p>", []ast.Context{ast.ContextUnquotedAttr, ast.ContextHTML}, ""},
	{ast.FormatMarkdown, "<script>{% show itea; using js %}var a = 1;{% end %}</script><p title={{ v }}>{{ v }}</p>", []ast.Context{ast.ContextUnquotedAttr, ast.ContextMarkdown}, ""},
	{ast.FormatHTML, "<script>{% show itea; using js %}var s = \"</script><a title={{ v }}>\";{% end %}</script>", nil, ":1:43: syntax error: unclosed JavaScript string at the end of the script"},
	// A js, css or json body in a html or markdown body.
	{ast.FormatJS, "{% macro M html %}<script>{% show itea; using js %}var a = {{ v }};{% end %}</script><p title={{ v }}>{{ v }}</p>{% end %}{{ v }}", []ast.Context{ast.ContextJS, ast.ContextUnquotedAttr, ast.ContextHTML, ast.ContextJS}, ""},
	{ast.FormatJS, "{% macro M html %}{% var x = itea; using js %}var s = \"</script><a title={{ v }}>\";{% end %}<script>{{ x }}</script>{% end %}", nil, ":1:56: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatJS, "{% macro M html %}<script>{% show itea; using js %}var s = \"</script><a title={{ v }}>\";{% end %}</script>{% end %}", nil, ":1:61: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatText, "{% macro M markdown %}{% var x = itea; using css %}a { content: \"</style><a title={{ v }}>\" }{% end %}{% end %}", nil, ":1:97: syntax error: using body ends in a different context"},
	// "<!--" is not checked in Markdown content.
	{ast.FormatMarkdown, "{% macro M html %}<script type=\"module\">a <!--b</script>{% end %}", nil, ":1:43: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "{% macro M markdown %}<script type=\"module\">a <!--b; c = {{ v }}</script>{{ v }}{% end %}{{ v }}", []ast.Context{ast.ContextJS, ast.ContextMarkdown, ast.ContextHTML}, ""},
}

func TestLexerTypedBodies(t *testing.T) {
	for _, test := range typedBodyTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		var ctxs []ast.Context
		for tok := range lex.Tokens() {
			if tok.typ == tokenLeftBraces {
				ctxs = append(ctxs, tok.ctx)
			}
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		} else if err == "" && !reflect.DeepEqual(ctxs, test.ctxs) {
			t.Errorf("source: %q, expecting contexts %v, got %v", test.src, test.ctxs, ctxs)
		}
	}
}

// TestLexerCutAssumptions checks that the parser cuts the newline after an
// else, default and end statement and a comment alone in its line, but not
// after a case statement, and that it places a comment in the line in which
// it ends, as the lexer assumes in startsAloneInLine and endLine.
func TestLexerCutAssumptions(t *testing.T) {
	for _, test := range []struct {
		src string
		cut bool
	}{
		{"{% if false %}\n{% else %}\nx{% end %}", true},
		{"{% switch 1 %}\n{% default %}\nx{% end %}", true},
		{"{% if false %}\n{% end %}\nx", true},
		{"{# c #}\nx", true},
		{"{% switch 1 %}\n{% case 1 %}\nx{% end %}", false},
		{"{% if false %}\n{% else %}{% if true %}{% end %}\nx{% end %}", false},
		{"{% if false %}\n{# a\nb #}{% else %}\nx{% end %}", false},
		{"{% if false %}\n{% else %}{# a\nb #}\nx{% end %}", true},
	} {
		tree, _, err := ParseTemplateSource([]byte(test.src), ast.FormatText, false, false)
		if err != nil {
			t.Fatalf("source: %q, unexpected error %s", test.src, err)
		}
		// find returns the text node that contains "x".
		var find func(nodes []ast.Node) *ast.Text
		find = func(nodes []ast.Node) *ast.Text {
			for _, node := range nodes {
				var text *ast.Text
				switch n := node.(type) {
				case *ast.Text:
					if strings.Contains(string(n.Text), "x") {
						return n
					}
				case *ast.If:
					text = find(n.Then.Nodes)
					if b, ok := n.Else.(*ast.Block); ok && text == nil {
						text = find(b.Nodes)
					}
				case *ast.Switch:
					for _, c := range n.Cases {
						if text == nil {
							text = find(c.Body)
						}
					}
				}
				if text != nil {
					return text
				}
			}
			return nil
		}
		text := find(tree.Nodes)
		if text == nil {
			t.Fatalf("source: %q, text not found", test.src)
		}
		if cut := text.Cut.Left > 0; cut != test.cut {
			t.Errorf("source: %q, expecting cut %t, got %t: update lexer.endLine", test.src, test.cut, cut)
		}
	}
}

// TestLexerStateFields checks the fields of lexState, scanState and mdState,
// so that a new field is not forgotten in joinLexStates, which must decide
// how to join its values at the end of the branches of a statement, and, if
// it is a slice, in scanState.clone. If the fields change, check these
// functions and then update the fields in this test.
func TestLexerStateFields(t *testing.T) {
	for _, test := range []struct {
		typ    reflect.Type
		fields []string
		slices []string
	}{
		{reflect.TypeFor[lexState](), []string{"ctx", "tagCtx", "state", "base"}, nil},
		{reflect.TypeFor[scanState](), []string{"quote", "jsComment", "jsDivision", "jsClass", "jsBraces",
			"jsLineCode", "jsClassic", "typeAttr", "attrNameChar", "jsClassStart", "jsClassDynamic",
			"jsParens", "jsNextParen", "jsParensFloor", "jsParensDeep", "jsIdentEnd", "cutSpaces",
			"jsNextName", "jsIdentName", "jsIdentParen", "jsIdentJoined", "jsDivisionUnknown",
			"jsLineCodeUnknown", "typeAttrUnknown", "htmlComment", "elemComment", "scriptEscaped", "md"}, []string{"jsBraces", "jsParens"}},
		{reflect.TypeFor[mdState](), []string{"backtick", "lineText", "lineStart", "quote", "fence"}, nil},
	} {
		var fields, slices []string
		for f := range test.typ.Fields() {
			fields = append(fields, f.Name)
			if f.Type.Kind() == reflect.Slice {
				slices = append(slices, f.Name)
			}
		}
		if !reflect.DeepEqual(fields, test.fields) {
			t.Errorf("%s has fields %v, expected %v: check joinLexStates and scanState.clone, and update this test",
				test.typ, fields, test.fields)
		}
		if !reflect.DeepEqual(slices, test.slices) {
			t.Errorf("%s has slice fields %v, expected %v: check scanState.clone, and update this test",
				test.typ, slices, test.slices)
		}
	}
	s := scanState{jsBraces: []int{1}, jsParens: []jsParen{jsParenOther}}
	c := s.clone()
	c.jsBraces[0] = 2
	c.jsParens[0] = jsParenControl
	if s.jsBraces[0] != 1 || s.jsParens[0] != jsParenOther {
		t.Errorf("scanState.clone does not copy the slices")
	}
}

// TestRegExpPrecederKeywords checks that isRegExpPrecederKeyword reports
// the keywords in regExpPrecederKeywords, and only them.
func TestRegExpPrecederKeywords(t *testing.T) {
	for _, k := range regExpPrecederKeywords {
		if !isRegExpPrecederKeyword([]byte(k)) {
			t.Errorf("isRegExpPrecederKeyword(%q) returns false, expected true", k)
		}
	}
	for _, k := range []string{"", "if", "while", "for", "with", "await", "yield", "of", "x", "typeofx", "instanceo", "Return"} {
		if isRegExpPrecederKeyword([]byte(k)) {
			t.Errorf("isRegExpPrecederKeyword(%q) returns true, expected false", k)
		}
	}
}

func TestLexerClosingBrace(t *testing.T) {
	for _, test := range closingBraceTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

var unclosedJSTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script>// a</script>", ""},
	{ast.FormatHTML, "<script>a // b</script>{{a}}", ""},
	{ast.FormatHTML, "<script>\"</script>\"{{a}}</script>", ":1:10: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "<script>'</script>'{{a}}</script>", ":1:10: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "<script>`a</script>{{a}}", ":1:11: syntax error: unclosed JavaScript template literal at the end of the script"},
	{ast.FormatHTML, "<script>`${ a </script>", ":1:15: syntax error: unclosed JavaScript template literal at the end of the script"},
	{ast.FormatHTML, "<script>if (a) /'/.test(b); var c = {{ v }};</script>", ""},
	{ast.FormatHTML, "<script>/a</script>", ":1:11: syntax error: unclosed JavaScript regular expression at the end of the script"},
	{ast.FormatHTML, "<script>/* a</script>", ":1:13: syntax error: unclosed JavaScript comment at the end of the script"},
	{ast.FormatHTML, "<script>var n = 1. / 2</script>", ""},
	{ast.FormatHTML, "<script>'a", ":1:11: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatHTML, "<script>a", ""},
	{ast.FormatMarkdown, "-     <script>\n\nIt's here.\n", ""},
	{ast.FormatMarkdown, "- a\n  ```\n  b\n```\n<script src=\"app.js\">\n```\n", ""},
	{ast.FormatJS, "a // b", ""},
	{ast.FormatJS, "'a", ":1:3: syntax error: unclosed JavaScript string at the end of the script"},
	{ast.FormatJS, "`a", ":1:3: syntax error: unclosed JavaScript template literal at the end of the script"},
	{ast.FormatJS, "/* a", ":1:5: syntax error: unclosed JavaScript comment at the end of the script"},
}

func TestLexerUnclosedJS(t *testing.T) {
	for _, test := range unclosedJSTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// markdownCodeTests contain sources with script and style elements that, in
// Markdown, could be in a code span or in a fenced code block, where the
// Markdown converter renders them as text.
var markdownCodeTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	// Code spans.
	{ast.FormatMarkdown, "Use `<script>` and don't forget it's async.\n\n<a title={{ v }}>x</a>\n", ":1:6: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `<style>` here.", ":1:6: syntax error: style element could be in a code span (write &lt;style in a <code> element)"},
	{ast.FormatMarkdown, "Use `a` and <script src=\"a.js\"></script>", ":1:13: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a` and <b>c</b> <script>d</script>", ":1:22: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`.\n<script>var b = {{ v }};</script>", ""},
	{ast.FormatMarkdown, "Use `a`.\n   <script>b</script>", ""},
	{ast.FormatMarkdown, "Use `a`.\n    <script>b</script>", ":2:5: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a\nb <script>` and it's async.", ":2:3: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a` <b title=\"c\nd\"> <script>e</script>", ":2:5: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`.\n\nb <script>c</script>", ""},
	{ast.FormatMarkdown, "Use `a`.\n  \nb <script>c</script>", ""},
	{ast.FormatMarkdown, "Use `a`.\n\\*\nb <script>", ":3:3: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`.\n{{ v }}<script>", ":2:8: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use \\`<script>a</script>", ""},
	{ast.FormatMarkdown, "Use \\\\`<script>a</script>", ":1:8: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "<script>var a = `b`;</script> <script>c</script>", ""},
	{ast.FormatMarkdown, "Use `</script>` and <b>", ""},
	{ast.FormatHTML, "Use `<script>a</script>`", ""},
	{ast.FormatHTML, "{% macro M markdown %}Use `<script>`{% end %}", ":1:28: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a` {% var x = itea; using html %}<script>b</script>{% end %}", ""},
	{ast.FormatMarkdown, "{% raw %}`{% end raw %}<script>a</script>", ":1:24: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	// Code spans in a paragraph with statements.
	{ast.FormatMarkdown, "Use `a`.\n{% if b %}<script>c</script>{% end %}", ":2:11: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`{% if b %}\n{% else %}\n<script>c</script>{% end %}", ":3:1: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`{% if b %}\n\n{% end %}c <script>", ":3:12: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`{% if b %}\n{% end %}\n\nc <script>", ":4:3: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "Use `a`.\n{% if b %}\n\n{% else %}\n\n{% end %}\nc <script>d</script>", ""},
	// Code spans in the branches of a statement.
	{ast.FormatMarkdown, "{% if a %}`{% end %}<script>b</script>", ":1:21: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "{% if a %}`{% else %}<script>b</script>{% end %}", ""},
	{ast.FormatMarkdown, "`{% if a %}\n{% end %}<script>b</script>", ":2:10: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "`{% if a %}\n{% else %}\n{% end %}<script>b</script>", ":3:10: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "`a`\n{% if b %}\n<script>c</script>\n{% end %}", ""},
	{ast.FormatMarkdown, "`{% switch a %}\n{% case 1 %}\n<script>b</script>{% end %}", ""},
	// A newline that the parser can cut does not end the line.
	{ast.FormatMarkdown, "`a`{# b\nc #}\n<script>d</script>", ":3:1: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "`a`{% if b\n%}{% if c %}\n<script>d</script>{% end %}{% end %}", ":3:1: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "`a`{% if b %}\n{% end %}\n<script>c</script>", ":3:1: syntax error: script element could be in a code span (write &lt;script in a <code> element)"},
	{ast.FormatMarkdown, "`a`{% if b %}\n{% end %}\n\n<script>c</script>", ""},
	// Code spans in the body of a for statement.
	{ast.FormatMarkdown, "{% for a in b %}`{{ a }}` {% end %}", ""},
	{ast.FormatMarkdown, "{% for a in b %}<script>c</script> `d` {% end %}", ":1:43: syntax error: for branches end in different contexts"},
	{ast.FormatMarkdown, "{% for a in b %}<script>c</script>{% if d %} `e`{% continue %}{% end %}\n{% end %}", ":1:52: syntax error: for branches end in different contexts"},
	{ast.FormatMarkdown, "{% for a in b %}<script>c</script> `d`{% break %}\n\n{% end %}", ""},
	{ast.FormatMarkdown, "{% for a in b %}\n<script>c</script>\nUse `d`.\n{% end %}", ""},
	{ast.FormatMarkdown, "{% for a in b %}\nc <script>d</script>\nUse `e`.\n{% end %}", ":4:4: syntax error: for branches end in different contexts"},
	{ast.FormatMarkdown, "{% for a in b %}\nc <script>d</script>\nUse `e`.\n\n{% end %}", ""},
	{ast.FormatMarkdown, "{% for a in b %}<script>c</script>\n`d`{% end %}", ":2:7: syntax error: for branches end in different contexts"},
	{ast.FormatMarkdown, "{% for a in b %}<script>c</script>\n> d{% end %}", ":2:7: syntax error: for branches end in different contexts"},
	{ast.FormatMarkdown, "{% for a in b %}{% else %}<script>c</script> `d` {% end %}", ""},
	{ast.FormatMarkdown, "Scripts: {% for _, s := range []string{\"a.js\"} %}<script src=\"{{ s }}\"></script>\n{% end %}", ""},
	{ast.FormatMarkdown, "<div>{% for a in b %}<script src=\"a.js\"></script>\n{% end %}</div>", ""},
	{ast.FormatMarkdown, "a {% for a in b %}> <script>c</script>\n{% end %}", ":1:21: syntax error: script element in a block quote"},
	// Fences and block quotes from the second iteration of a for statement.
	{ast.FormatMarkdown, "a {% for _, x := range []int{1, 2} %}~~~\n{% end %}\n\n<script>\n~~~\n\nIt is a ` character.\n\n<a title={{ v }}>x</a>\n", ":4:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "a {% for a in b %}```\n{% end %}\n\n<script>\n```\n\nIt's here.\n", ":4:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "a {% for a in b %}- ```\n{% end %}\n<script>", ":3:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% for a in b %}\n```\nc\n```\n{% end %}\n<script>d</script>", ""},
	// Fenced code blocks.
	{ast.FormatMarkdown, "```html\n<script src=\"app.js\">\n```\n", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "~~~\n<style>\n~~~\n", ":2:1: syntax error: style element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "a\n```\nb <script>\n", ":3:3: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "```\na\n```\n<script>var b = {{ v }};</script>", ""},
	{ast.FormatMarkdown, "```\na\n```  \n<script>b</script>", ""},
	{ast.FormatMarkdown, "```\r\na\r\n```\r\n<script>b</script>", ""},
	{ast.FormatMarkdown, "```\n<b>\n````\n<script>a</script>", ""},
	{ast.FormatMarkdown, "````\n```\n<script>", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "```\n~~~\n<script>", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "```\n``` a\n<script>", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "~~~ a`b\n<script>", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "``` a`b\n<script>c</script>", ""},
	{ast.FormatMarkdown, "```a```\n<script>b</script>", ""},
	{ast.FormatMarkdown, "``\n<script>a</script>", ""},
	{ast.FormatMarkdown, "a ```\n<script>b</script>", ""},
	{ast.FormatHTML, "```\n<script>a</script>\n```", ""},
	// Fences after list markers.
	{ast.FormatMarkdown, "- ```html\n  <b>\n  ```\n\n```\n<script>\n```\n\n<a title={{ v }}>x</a>\n", ":6:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- ```\n  <script>", ":2:3: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "1. ~~~\n   <script>", ":2:4: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "10) ```\n<script>", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- - ```\n<script>", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "* ```\n  a\n  ```\n<script>b</script>", ""},
	{ast.FormatMarkdown, "```\n- ```\n<script>", ":3:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "-```\n<script>a</script>", ""},
	{ast.FormatMarkdown, "-     ```\n<script>a</script>", ""},
	{ast.FormatMarkdown, "-    ```\n<script>", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- a ```\n<script>b</script>", ""},
	// Block quotes.
	{ast.FormatMarkdown, "> ```html\n> <script src=\"app.js\">\n> ```\n", ":2:3: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, ">     <script>\n\nHello {{ v }}", ":1:7: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, "   > <style>", ":1:6: syntax error: style element in a block quote"},
	{ast.FormatMarkdown, "> a\n<script>b</script>", ""},
	{ast.FormatMarkdown, "a > <script>b</script>", ""},
	{ast.FormatMarkdown, "\\> <script>a</script>", ""},
	{ast.FormatMarkdown, "{% if a %}> {% end %}<script>b</script>", ":1:22: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, "> a{% if b %}\n{% end %}\n<script>c</script>", ":3:1: syntax error: script element in a block quote"},
	// Block quotes after a show.
	{ast.FormatMarkdown, "{{ v }}\n>     <script>\n\nIt is a ` character.\n\n<a title={{ v }}>x</a>\n", ":2:7: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, "{{ v }}> <script>", ":1:10: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, "{{ v }}{% if a %}{{ b }}{% end %}> <script>", ":1:36: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, "{% if a %}b{% end %}> <script>", ":1:23: syntax error: script element in a block quote"},
	{ast.FormatMarkdown, "a{{ v }}> <script>b</script>", ""},
	{ast.FormatMarkdown, "{{ v }}a> <script>b</script>", ""},
	{ast.FormatMarkdown, "<b>{{ v }}</b>> <script>a</script>", ""},
	// Indented fences.
	{ast.FormatMarkdown, "   ```\n<script>", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- a\n    ```\n    <script>\n    ```\n", ":3:5: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- a\n\t```\n\t<script>\n", ":3:2: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- a\n    ```\n    b\n    ```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "- a\n    ```\n    b\n\n    c\n    ```\n<script>d</script>", ""},
	{ast.FormatMarkdown, "```\n    ```\n<script>", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "  ```\n   ```\n<script>a</script>", ""},
	{ast.FormatMarkdown, "  ```\n    ```\n<script>", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "- a\n     ```\n    ```\n<script>b</script>", ""},
	{ast.FormatMarkdown, "- a\n    ```\n     ```\n<script>", ":4:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "    ```\n    <script>\n    ```\n{{ v }}", ""},
	{ast.FormatMarkdown, "a\n\n    ```\n    <script>\n    ```\n{{ v }}", ""},
	// Fences after a show, a statement or a comment in their line.
	{ast.FormatMarkdown, "{% if true %}```html{% end %}\n<script>\n```\n\n<a title={{ v }}>x</a>\n", ":2:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{# a #}```html\n<script>\n```\n", ":2:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "a\n  {# b #} ~~~\n<style>", ":3:1: syntax error: style element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% if a %}- ```{% end %}\n  <script>", ":2:3: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "```\n{# a #}```\n<script>", ":3:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% raw %}```{% end raw %}\n<script>", ":2:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatHTML, "{% macro M markdown %}```\n<script>\n```\n{% end %}", ":2:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{{ a }}```html\n<script>\n```\n", ":2:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{{ a }}{% if b %}{{ c }}{% end %}~~~\n<style>", ":2:1: syntax error: style element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{{ a }}\n{# b #}```html\n<script>\n```\n", ":3:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{# a #}```b``` c\n<script>d</script>", ""},
	{ast.FormatMarkdown, "{# a #}``\n<script>b</script>", ""},
	{ast.FormatMarkdown, "a{# b #}```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "a{{ b }}```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "{{ a }}b```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "    {# a #}```\n<script>b</script>", ""},
	// Fences after a line that ends with a show.
	{ast.FormatMarkdown, "{{ a }}\n```\n<script>", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{{ a }}\n```\nb\n```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "a {{ b }}\n```\nc\n```\n<script>d</script>", ""},
	{ast.FormatMarkdown, "{{ render \"a.md\" }}\n```\nb\n```\n<script>c</script>", ":5:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{{ render \"a.md\" }}\n{% if b %}\n{% end %}\n```\nc\n```\n<script>d</script>", ":7:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{{ render \"a.md\" }}\n\n```\nb\n```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "{{ render \"a.md\" }}\nb\n```\nc\n```\n<script>d</script>", ""},
	{ast.FormatMarkdown, "a {{ render \"b.md\" }}\n```\nc\n```\n<script>d</script>", ""},
	{ast.FormatMarkdown, "{% show render \"a.md\" %}\n```\nb\n```\n<script>c</script>", ":5:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{%% show render \"a.md\" %%}\n```\nb\n```\n<script>c</script>", ":5:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% if a %}\n```\nb\n```\n<script>c</script>", ""},
	// Fenced code blocks in the branches of a statement.
	{ast.FormatMarkdown, "{% if a %}\n```\n{% end %}\n<script>", ":4:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% if a %}\n```\n{% else %}\n~~~\n{% end %}\n~~~\n<script>", ":7:1: syntax error: script element could be in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% if a %}\n```\n{% else %}\n```\n{% end %}\n<script>", ":6:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% if a %}\n```\n{% else %}\n```\n{% end %}\nb\n```\n<script>c</script>", ""},
	{ast.FormatMarkdown, "{% if a %}\n```\nb\n```\n{% end %}\n<script>c</script>", ""},
	{ast.FormatMarkdown, "```{{ a }}\n<script>", ":2:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% raw %}\n```\n{% end raw %}\n<script>", ":4:1: syntax error: script element in a fenced code block (use an indented code block)"},
	// Fenced code blocks in the body of a for statement.
	{ast.FormatMarkdown, "{% for a in b %}\n```\n{{ a }}\n```\n{% end %}\n<script>c</script>", ""},
	{ast.FormatMarkdown, "{% for a in b %}\n```\n{{ a }}\n{% end %}", ""},
	{ast.FormatMarkdown, "{% for a in b %}\n<script>c</script>\n```\n{% end %}", ":4:4: syntax error: for branches end in different contexts"},
	{ast.FormatMarkdown, "```\n{% for a in b %}\n```\n<script>c</script>\n{% end %}", ":5:4: syntax error: for branches end in different contexts"},
	// Fenced code blocks in the body of a macro or using statement.
	{ast.FormatHTML, "{% macro M markdown %}\n```\n<script>\n```\n{% end %}", ":3:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "{% macro M %}\n```\n{% end %}\n<script>a</script>", ""},
	{ast.FormatMarkdown, "```\n{% macro M %}\n<script>a</script>\n{% end %}", ""},
	{ast.FormatMarkdown, "{% show itea; using %}\n```\n{% end %}\n<script>", ":4:1: syntax error: script element in a fenced code block (use an indented code block)"},
	{ast.FormatMarkdown, "```\n{% show itea; using %}\n```\n{% end %}\n<script>a</script>", ""},
}

func TestLexerMarkdownCode(t *testing.T) {
	for _, test := range markdownCodeTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// commentTests contain sources with script and style elements that could be
// in an HTML comment that ends before their end tag.
var commentTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<!-- <script> -->\n<p>Write `<a title={{ v }}>x</a>` here.</p>\n", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <style> -->", ":1:6: syntax error: style element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script>a --> b</script>", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script title=\"-->\">a</script>", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script a-->", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <style>a --!> b</style>", ":1:6: syntax error: style element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script type=\"application/ld+json\">{\"a\": \"-->\"}</script>", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script>\n{{ v }}\n-->\n<p>", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script>{# --> #}</script> -->", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<!-- <script src=\"a.js\"></script> -->", ""},
	{ast.FormatHTML, "<!--[if lt IE 9]><script src=\"a.js\"></script><![endif]-->", ""},
	{ast.FormatHTML, "<!-- <style>a { b: c }</style> -->", ""},
	{ast.FormatHTML, "<!-- <script>{{ \"</script>\" }}</script> -->", ""},
	{ast.FormatHTML, "<!-- a --> <script>b --> c</script>", ""},
	{ast.FormatHTML, "<!--> <script>a --> b</script>", ""},
	{ast.FormatHTML, "<!---> <script>a --> b</script>", ""},
	{ast.FormatHTML, "<!-- <script>a</script> --> <script>b --> c</script>", ""},
	{ast.FormatHTML, "<!-- <script type=\"text/plain\">a --> b</script>", ""},
	{ast.FormatHTML, "<p>a<!-- b</p><script>c</script>", ""},
	{ast.FormatHTML, "<script>var a = \"<!--\";</script><script>b --> c</script>", ""},
	{ast.FormatHTML, "<a title=\"<!--\"><script>a --> b</script>", ""},
	{ast.FormatHTML, "<script>a</script><!-- <script>b</script> --> <script>c --> d</script>", ""},
	{ast.FormatHTML, "<!-- a --!> <script>b --> c</script>", ":1:13: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "<textarea><!--</textarea><script>a --> b</script>", ":1:26: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "{% raw %}<!--{% end raw %}<script>a --> b</script>", ":1:27: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "{% macro M html %}<!-- <script> -->{% end %}", ":1:24: syntax error: script element could be in an HTML comment that ends before its end tag"},
	// Comments in the branches of a statement.
	{ast.FormatHTML, "{% if a %}<!--{% end %}<script>b --> c</script>", ":1:24: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "{% if a %}<!--{% else %}-->{% end %}<script>b --> c</script>", ":1:37: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatHTML, "{% if a %}<!-- {% end %}<script>b</script>{% if a %} -->{% end %}", ""},
	// Comments in the body of a for statement.
	{ast.FormatHTML, "{% for x in xs %}<script>a --> b</script><!--{% end %}", ":1:49: syntax error: for branches end in different contexts"},
	{ast.FormatHTML, "{% for x in xs %}<!-- {{ x }} -->{% end %}<script>a --> b</script>", ""},
	{ast.FormatHTML, "{% for x in xs %}<b>a --> b</b><!--{% end %}", ""},
	{ast.FormatHTML, "{% for x in xs %}<script>a</script><!--{% break %}-->{% end %}", ""},
	// Markdown.
	{ast.FormatMarkdown, "<!-- <script> -->\n\nIt is a ` character.\n\n<a title={{ v }}>x</a>\n", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<!-- <script> -->\n\nIt's here.\n\n<a title={{ v }}>x</a>\n", ":1:6: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "Use `<!--` to start a comment.\n\n<script>\n// a --> b\n</script>\n", ":3:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<!-- <script src=\"a.js\"></script> -->\n", ""},
	{ast.FormatMarkdown, "<!-- a -->\n\n<script>b</script>\n", ""},
	{ast.FormatMarkdown, "\\<!-- <script>a --> b</script>", ""},
	// In Markdown, a "-->" does not end a comment, because the converter
	// escapes it when it is not in raw HTML.
	{ast.FormatMarkdown, "<div>\n<!-- old\n\nUse --> to end a comment.\n\n<script>\nvar a = 1; // -->\nvar b = `<a title={{ v }}>x</a>`;\n</script>\n", ":6:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<div>\n<!-- old\n\nUse `-->` to end a comment.\n\n<script>// -->\n</script>\n", ":6:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "- <!-- old\n\nUse --> here.\n\n<script>// -->\n</script>\n", ":5:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "> <!-- old\n\nUse --> here.\n\n<script>// -->\n</script>\n", ":5:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<!-- a\n`-->`\n<script>b --> c</script>", ":3:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<!-- a -->\n\n<script>\n<!--\nb();\n//-->\n</script>\n", ":3:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	// In Markdown, a "<!--" is also considered in code spans and code blocks.
	{ast.FormatMarkdown, "<div>\n```\n<!-- a\n```\n</div>\n\n<script>// -->\n`<a title={{ v }}>x</a>`</script>\n", ":7:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<pre>\n\n    <!-- a\n</pre>\n\n<script>// -->\n`<a title={{ v }}>x</a>`</script>\n", ":6:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "```html\n<!--\n```\n<script>a --> b</script>", ":4:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "    <!--\n\n<script>a --> b</script>", ":3:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "<!--\n```\n-->\n```\n<script>a --> b</script>", ":5:1: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "{% macro M html %}<!-- <script> -->{% end %}", ":1:24: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "{% macro M html %}<!-- a --> <script>b --> c</script>{% end %}", ""},
	// In Markdown, the elements in the body of a for statement are checked as
	// if a comment were open.
	{ast.FormatMarkdown, "{% for _, s := range []string{\"a.js\", \"b.js\"} %}\n<!-- {{ s }} -->\n<script src=\"{{ s }}\"></script>\n{% end %}\n", ""},
	{ast.FormatMarkdown, "{% for x in xs %}<script>a --> b</script><!--{% end %}", ":1:18: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "{% for x in xs %}<script>a --> b</script>{% end %}", ":1:18: syntax error: script element could be in an HTML comment that ends before its end tag"},
	{ast.FormatMarkdown, "{% for x in xs %}<style>a</style>{% end %}<script>b --> c</script>", ""},
}

func TestLexerElementsInComments(t *testing.T) {
	for _, test := range commentTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

// escapedScriptTests contain sources with a "<script" after a "<!--" in the
// content of a script element, where an end tag does not close the element.
var escapedScriptTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script>\n<!--\n// The <script> and </script> tags are added below.\nvar name = {{ v }};\n// -->\n</script>", ":3:8: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>var s = \"<!--<script>\";</script><p>{{ v }}</p>", ":1:22: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script><!--\ndocument.write('<script src=x><\\/script>');\n</script><p>{{ v }}</p>", ":2:17: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script type=\"application/ld+json\">{\"a\": \"<!--<script>\"}</script>", ":1:47: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script type=\"module\">var s = '<!--', t = '<script>';</script>", ":1:44: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script><!-- <SCRIPT ></script>", ":1:14: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script><!-- <script/></script>", ":1:14: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>// <!-- <script\n</script>", ":1:17: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>var s = '<!-- <{{ v }}';</script>", ":1:23: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>var s = '<!-- <scr{# c #}ipt>';</script>", ":1:23: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>{% raw %}<!--{% end raw %} <script></script>", ":1:36: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatJS, "var s = \"<!--<script>\";", ":1:14: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "{% macro M js %}var s = \"<!--<script>\";{% end %}", ":1:30: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatMarkdown, "<script>\n<!--\n<script>\n</script>", ":3:1: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script><!--\ndocument.write('<scr' + 'ipt src=x><\\/script>');\n// -->\n</script>", ""},
	{ast.FormatHTML, "<script><!--\ndocument.write('<\\script src=x><\\/script>');\n// -->\n</script>", ""},
	{ast.FormatHTML, "<script>var a = '<!-- a -->', b = '<script>';</script>", ""},
	{ast.FormatHTML, "<script>var a = '<!-->', b = '<script>';</script>", ""},
	{ast.FormatHTML, "<script>var a = '<!--->', b = '<script>';</script>", ""},
	{ast.FormatHTML, "<script>var a = '<!-- <scripts>';</script>", ""},
	{ast.FormatHTML, "<script>var a = '<script>';</script>", ""},
	{ast.FormatHTML, "<script>var a = '<!--';</script><script>var b = '<script>';</script>", ""},
	{ast.FormatHTML, "<style><!-- <script></style>", ""},
	{ast.FormatHTML, "<script type=\"text/plain\"><!-- <script></script>", ""},
	// Statements.
	{ast.FormatHTML, "<script>var a = '{% if b %}<!--{% end %}', c = '<script>';</script>", ":1:49: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>var a = '{% if b %}<!--{% else %}-->{% end %}', c = '<script>';</script>", ":1:62: syntax error: '<script' after '<!--' could prevent the end tag from closing the script element"},
	{ast.FormatHTML, "<script>{% for x in xs %}<!--{% end %}</script>", ":1:33: syntax error: for branches end in different contexts"},
	{ast.FormatHTML, "<script>{% for x in xs %}// <!-- {{ x }} -->\n{% end %}</script>", ""},
}

func TestLexerEscapedScripts(t *testing.T) {
	for _, test := range escapedScriptTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

var htmlLikeCommentTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<script><!-- it's\n</script>", ""},
	{ast.FormatHTML, "<script type=\"text/javascript\"><!--\n</script>", ""},
	{ast.FormatHTML, "<script {% if a %}type=\"text/javascript\"{% end %}><!--\n</script>", ""},
	{ast.FormatHTML, "<script type=\"module\"></script><script><!--\n</script>", ""},
	{ast.FormatHTML, "<script type=\"module\">a < !--b; '<!--'</script>", ""},
	{ast.FormatMarkdown, "-     <script type=\"module\" src=\"app.js\">\n\n<!-- not here -->\n", ""},
	{ast.FormatHTML, "<script type type=\"module\"><!--\n</script>", ""},
	{ast.FormatHTML, "<script type=\"text/javascript\" type=\"module\"><!--\n</script>", ""},
	{ast.FormatHTML, "<script type=\"module\" type=\"text/javascript\"><!--\n</script>", ":1:46: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script type=\"module\"><!--\n</script>", ":1:23: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script type=\" Module \">a <!--b\n</script>", ":1:27: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script type=\"{{ t }}\"><!--\n</script>", ":1:24: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script {% if a %}type=\"module\"{% end %}><!--\n</script>", ":1:42: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script {% if a %}type=\"text/javascript\"{% end %} type=\"module\"><!--\n</script>", ":1:65: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script {% for x in xs %}type=\"text/javascript\" {% end %}type=\"module\"><!--\n</script>", ":1:72: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script {% if a %}type {% end %}type=\"module\"><!--\n</script>", ":1:47: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "<script {{ x }} type=\"module\"><!--\n</script>", ":1:31: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatHTML, "{% macro M js %}<!--\n{% end %}", ":1:17: syntax error: '<!--' could start a comment or be an operator"},
	{ast.FormatJS, "<!-- it's\n{{a}}", ":1:1: syntax error: '<!--' could start a comment or be an operator"},
}

func TestLexerHTMLLikeComments(t *testing.T) {
	for _, test := range htmlLikeCommentTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

var tagAttributeTests = []struct {
	src string
	err string
}{
	{"<div {{ k }}=\"v\">", ""},
	{"<div {% if a %}x{% end %}y>", ""},
	{"<script {{ attrs }}></script>", ""},
	{"<script nonce=\"{{ n }}\"></script>", ""},
	{"<script {% if a %}async{% else %}defer{% end %} type=\"text/plain\"></script>", ""},
	{"<script {% if a %}x{% end %}type=\"text/plain\"></script>", ":1:29: syntax error: attribute name could be joined to the previous one"},
	{"<script {{ x }}type=\"text/plain\"></script>", ":1:16: syntax error: attribute name could be joined to the previous one"},
	{"<script {{ k }}=\"v\"></script>", ":1:16: syntax error: '=' could start an attribute name or value"},
	{"<script type {% if a %}=\"text/plain\"{% end %}></script>", ":1:24: syntax error: '=' could start an attribute name or value"},
	{"<script a=\"1\" =\"2\"></script>", ":1:15: syntax error: '=' could start an attribute name or value"},
	{"<style {{ k }}=\"v\"></style>", ":1:15: syntax error: '=' could start an attribute name or value"},
}

func TestLexerTagAttributes(t *testing.T) {
	for _, test := range tagAttributeTests {
		lex := scanTemplate([]byte(test.src), ast.FormatHTML, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

var tagNameTests = []struct {
	format ast.Format
	src    string
	err    string
}{
	{ast.FormatHTML, "<h{{ n }}>{{ v }}</h{{ n }}>", ""},
	{ast.FormatHTML, "<div{% if a %} id=\"a\"{% end %}>", ""},
	{ast.FormatHTML, "</{{ tag }}>", ""},
	{ast.FormatHTML, "<{{ tag }}>", ":1:2: syntax error: tag name could be script or style"},
	{ast.FormatHTML, "<{# c #}script>", ":1:2: syntax error: tag name could be script or style"},
	{ast.FormatHTML, "<s{{ x }}>", ":1:3: syntax error: tag name could be script or style"},
	{ast.FormatHTML, "<script{{ x }}>", ":1:8: syntax error: tag name could continue after script (add a space after it)"},
	{ast.FormatHTML, "<script{% if a %} async{% end %}>", ":1:8: syntax error: tag name could continue after script (add a space after it)"},
	{ast.FormatHTML, "<style{{ x }}>", ":1:7: syntax error: tag name could continue after style (add a space after it)"},
	{ast.FormatHTML, "<STY{% if a %}LE{% end %}>", ":1:5: syntax error: tag name could be script or style"},
	{ast.FormatMarkdown, "<{{ tag }}>", ":1:2: syntax error: tag name could be script or style"},

	// End tags in the content of script and style elements.
	{ast.FormatHTML, "<script></{{ t }}></script>", ":1:9: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>var s = \"</{{ t }}>\";</script>", ":1:18: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>var s = `</SCRIPT{{ x }}>`;</script>", ":1:18: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>// </scr{# c #}ipt>\n</script>", ":1:12: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>/</{{ t }}/;</script>", ":1:10: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script type=\"application/ld+json\">{\"a\": \"</{{ t }}>\"}</script>", ":1:43: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<style>a::before { content: \"</{{ t }}>\"; }</style>", ":1:30: syntax error: end tag could close a style element (write <\\/ for a literal </)"},
	{ast.FormatMarkdown, "<script></{{ t }}></script>", ":1:9: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>var s = \"<\\/{{ t }}>\";</script>", ""},
	{ast.FormatHTML, "<script>var s = \"</scripts{{ x }}>\";</script>", ""},
	{ast.FormatHTML, "<script>var s = \"</style{{ x }}>\";</script>", ""},
	{ast.FormatHTML, "<script type=\"text/plain\"></{{ t }}></script>", ""},
	{ast.FormatHTML, "<p></{{ tag }}></p>", ""},
	{ast.FormatHTML, "<style></{{ t }}></style>", ":1:8: syntax error: end tag could close a style element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<style>a::before { content: \"</STYLE{{ x }}>\"; }</style>", ":1:30: syntax error: end tag could close a style element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script type=\"application/ld+json\"></{{ t }}></script>", ":1:36: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>/* </{{ t }} */</script>", ":1:12: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>var s = \"</{% if a %}script{% end %}>\";</script>", ":1:18: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script type=\"{{ t }}\">var s = \"</{{ x }}>\";</script>", ":1:33: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "{% macro M js %}var s = \"</{{ t }}>\";{% end %}", ":1:26: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "{% show itea; using js %}var s = \"</{{ t }}>\";{% end %}", ":1:35: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatHTML, "<script>var s = \"</scx{{ x }}>\";</script>", ""},

	// JavaScript, JSON and CSS files, which can be rendered in script and
	// style elements.
	{ast.FormatJS, "var s = \"</{{ t }}>\";", ":1:10: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatJSON, "{\"a\": \"</{{ t }}>\"}", ":1:8: syntax error: end tag could close a script element (write <\\/ for a literal </)"},
	{ast.FormatCSS, "a::before { content: \"</{{ t }}>\"; }", ":1:23: syntax error: end tag could close a style element (write <\\/ for a literal </)"},
	{ast.FormatText, "</{{ t }}>", ""},

	// A '<' followed by shows, statements or comments.
	{ast.FormatHTML, "<script>var h = \"<{# c #}/script>\";</script>", ":1:18: syntax error: '<' followed by a statement or comment could start a script end tag"},
	{ast.FormatHTML, "<script>var h = \"<{% if a %}{% end %}/script>\";</script>", ":1:18: syntax error: '<' followed by a statement or comment could start a script end tag"},
	{ast.FormatHTML, "<script>var h = \"<{{ e }}/script>\";</script>", ":1:26: syntax error: end tag could close a script element"},
	{ast.FormatHTML, "<script>var h = \"<{{ e }}/SCRIPT>\";</script>", ":1:26: syntax error: end tag could close a script element"},
	{ast.FormatHTML, "<script>var h = \"<{{ e }}/SCRIPT\";</script>", ""},
	{ast.FormatHTML, "<script>var h = \"<{{ a }}{{ b }}/scr{{ c }}ipt>\";</script>", ":1:33: syntax error: end tag could close a script element"},
	{ast.FormatHTML, "<script>var h = \"<{{ a }}{% if b %}{% end %}/b>\";</script>", ":1:26: syntax error: '<' followed by a statement or comment could start a script end tag"},
	{ast.FormatCSS, "a::before { content: \"<{{ e }}/style>\"; }", ":1:31: syntax error: end tag could close a style element"},
	{ast.FormatJS, "var a = 1 <{# c #} 2;", ":1:11: syntax error: '<' followed by a statement or comment could start a script end tag"},
	{ast.FormatCSS, "a::before { content: \"<{% if b %}b{% end %}>\"; }", ":1:23: syntax error: '<' followed by a statement or comment could start a style end tag"},
	{ast.FormatHTML, "<script>var h = \"<{{ tag }}>\";</script>", ""},
	{ast.FormatHTML, "<script>var h = \"<{{ e }}/b>\";</script>", ""},
	{ast.FormatHTML, "<script>var h = \"<{{ e }} /script>\";</script>", ""},
	{ast.FormatHTML, "<script>if (a <{{ n }}) {}</script>", ""},
	{ast.FormatHTML, "<p><{{ e }}/script></p>", ":1:5: syntax error: tag name could be script or style"},
}

func TestLexerTagNames(t *testing.T) {
	for _, test := range tagNameTests {
		lex := scanTemplate([]byte(test.src), test.format, false)
		for range lex.Tokens() {
		}
		var err string
		if lex.err != nil {
			err = lex.err.Error()
		}
		if err != test.err {
			t.Errorf("source: %q, expecting error %q, got %q", test.src, test.err, err)
		}
	}
}

func TestLexerMacroOrUsingContexts(t *testing.T) {
CONTEXTS:
	for source, contexts := range macroAndUsingContextTests {
		text := []byte(source)
		lex := scanTemplate(text, ast.FormatText, false)
		var i int
		for tok := range lex.Tokens() {
			if tok.typ == tokenEOF {
				break
			}
			if tok.typ != tokenEndStatement {
				continue
			}
			if i >= len(contexts) {
				t.Errorf("source: %q, missing context in test\n", source)
				continue CONTEXTS
			}
			if tok.ctx != contexts[i] {
				t.Errorf("source: %q, for %s unexpected %s, expecting %s\n", source, tok, tok.ctx, contexts[i])
				continue CONTEXTS
			}
			i++
		}
		if lex.err != nil {
			t.Errorf("source: %q, error %s\n", source, lex.err)
		}
		if i < len(contexts) {
			t.Errorf("source: %q, less contexts\n", source)
		}
	}
}

func TestPositions(t *testing.T) {
	for _, test := range positionTests {
		var lex = scanTemplate([]byte(test.src), ast.FormatHTML, false)
		var i int
		for tok := range lex.Tokens() {
			if tok.typ == tokenEOF {
				break
			}
			pos := test.pos[i]
			if tok.pos.Line != pos.Line {
				t.Errorf("source: %q, token: %s, unexpected line %d, expecting %d\n",
					test.src, tok.String(), tok.pos.Line, pos.Line)
			}
			if tok.pos.Column != pos.Column {
				t.Errorf("source: %q, token: %s, unexpected column %d, expecting %d\n",
					test.src, tok.String(), tok.pos.Column, pos.Column)
			}
			if tok.pos.Start != pos.Start {
				t.Errorf("source: %q, token: %s, unexpected start %d, expecting %d\n",
					test.src, tok.String(), tok.pos.Start, pos.Start)
			}
			if tok.pos.End != pos.End {
				t.Errorf("source: %q, token: %s, unexpected end %d, expecting %d\n",
					test.src, tok.String(), tok.pos.End, pos.End)
			}
			i++
		}
		if lex.err != nil {
			t.Errorf("source: %q, error %s\n", test.src, lex.err)
		}
		if i < len(test.pos) {
			t.Errorf("source: %q, less lines\n", test.src)
		}
	}
}

func TestLexerReadTag(t *testing.T) {
	for _, test := range scanTagTests {
		src := []byte(test.src)
		var l = &lexer{
			text:   src,
			src:    src,
			line:   1,
			column: 1,
			ctx:    ast.ContextHTML,
		}
		tag, p := l.scanTag(0)
		if tag != test.tag {
			t.Errorf("source: %q, unexpected tag %q, expecting %q\n", test.src, tag, test.tag)
		}
		if p != test.p {
			t.Errorf("source: %q, unexpected position %d, expecting %d\n", test.src, p, test.p)
		}
		if l.line != test.line {
			t.Errorf("source: %q, unexpected line %d, expecting %d\n", test.src, l.line, test.line)
		}
		if l.column != test.column {
			t.Errorf("source: %q, unexpected column %d, expecting %d\n", test.src, l.column, test.column)
		}
	}
}

func TestLexerReadAttribute(t *testing.T) {
	for _, test := range scanAttributeTests {
		src := []byte(test.src)
		var l = &lexer{
			text:   src,
			src:    src,
			line:   1,
			column: 1,
			ctx:    ast.ContextHTML,
		}
		attr, value, p := l.scanAttribute(0)
		if attr != test.attr {
			t.Errorf("source: %q, unexpected attribute %q, expecting %q\n", test.src, attr, test.attr)
		}
		if value != test.value {
			t.Errorf("source: %q, unexpected value %t, expecting %t\n", test.src, value, test.value)
		}
		if value && test.quote != 0 && l.src[p] != test.quote {
			t.Errorf("source: %q, unexpected quote %q, expecting %q\n", test.src, string(l.src[p]), string(test.quote))
		}
		if p != test.p {
			t.Errorf("source: %q, unexpected position %d, expecting %d\n", test.src, p, test.p)
		}
		if l.line != test.line {
			t.Errorf("source: %q, unexpected line %d, expecting %d\n", test.src, l.line, test.line)
		}
		if l.column != test.column {
			t.Errorf("source: %q, unexpected column %d, expecting %d\n", test.src, l.column, test.column)
		}
	}
}

var endRawIndexTests = []struct {
	src    string
	marker string
	index  int
}{
	{"", "", -1},
	{"a", "", -1},
	{"{", "", -1},
	{"ab {%", "", -1},
	{"ab {% for %} cd", "", -1},
	{"ab {% end %} cd", "", 3},
	{"ab {% end %", "", -1},
	{"ab {% endraw %} cd", "", -1},
	{"ab {% end raw %} cd", "", 3},
	{"ab {% for %} {% end %} cd", "", 13},
	{"ab {% for %} {% end for %} cd", "", -1},
	{"ab {% for %} {% end raw %} cd", "", 13},
	{"ab {%end%} cd", "", 3},
	{"ab {%end raw%} cd", "", 3},
	{"ab {% end {%\t\nend\nraw %}", "", 10},
	{"ab {% end raw", "", -1},
	{"ab {% end raw code %} cd", "code", 3},
	{"ab {% end code %} cd", "code", 3},
	{"ab {% end raw doc %} cd", "code", -1},
	{"ab {% end raw doc %} {% end raw code %} cd", "code", 21},
	{"ab {%\tend\r\n%}", "", 3},
	{"ab {% \x00 end \x12 \x85 %}", "", 3},
	{"ab {% \uFFFD end %}", "", -1},
}

func TestLexRawContent(t *testing.T) {
	for _, test := range endRawIndexTests {
		var marker []byte
		if test.marker != "" {
			marker = []byte(test.marker)
		}
		if i := endRawIndex([]byte(test.src), marker); i != test.index {
			t.Errorf("source: %q, marker: %q: unexpected index %d, expecting %d",
				test.src, test.marker, i, test.index)
		}
	}
}

func TestNoParseShow(t *testing.T) {
	var lex = scanTemplate([]byte("a{{ v }}b"), ast.FormatHTML, true)
	tokens := lex.Tokens()
	if tok := <-tokens; tok.typ != tokenText {
		t.Errorf("unexpected token %s, expecting text", tok)
	}
	if tok := <-tokens; tok.typ != tokenEOF {
		t.Errorf("unexpected token %s, expecting END", tok)
	}
	lex.Stop()
}

// TestNumbers tests the lexNumber method. The tests are adapted from the
// tests in the "/src/cmd/compile/internal/syntax/scanner_test.go" file in the
// Go repository. That file is copyright "The Go Authors".
func TestNumbers(t *testing.T) {
	for _, test := range []struct {
		typ              tokenTyp
		src, tokens, err string
	}{
		// binaries
		{tokenInt, "0b0", "0b0", ""},
		{tokenInt, "0b1010", "0b1010", ""},
		{tokenInt, "0B1110", "0B1110", ""},

		{tokenInt, "0b", "0b", "binary literal has no digits"},
		{tokenInt, "0b0190", "0b0190", "invalid digit '9' in binary literal"},
		{tokenInt, "0b01a0", "0b01 a0", ""}, // only accept 0-9

		{tokenFloat, "0b.", "0b.", "invalid radix point in binary literal"},
		{tokenFloat, "0b.1", "0b.1", "invalid radix point in binary literal"},
		{tokenFloat, "0b1.0", "0b1.0", "invalid radix point in binary literal"},
		{tokenFloat, "0b1e10", "0b1e10", "'e' exponent requires decimal mantissa"},
		{tokenFloat, "0b1P-1", "0b1P-1", "'P' exponent requires hexadecimal mantissa"},

		{tokenImaginary, "0b10i", "0b10i", ""},
		{tokenImaginary, "0b10.0i", "0b10.0i", "invalid radix point in binary literal"},

		// octals
		{tokenInt, "0o0", "0o0", ""},
		{tokenInt, "0o1234", "0o1234", ""},
		{tokenInt, "0O1234", "0O1234", ""},

		{tokenInt, "0o", "0o", "octal literal has no digits"},
		{tokenInt, "0o8123", "0o8123", "invalid digit '8' in octal literal"},
		{tokenInt, "0o1293", "0o1293", "invalid digit '9' in octal literal"},
		{tokenInt, "0o12a3", "0o12 a3", ""}, // only accept 0-9

		{tokenFloat, "0o.", "0o.", "invalid radix point in octal literal"},
		{tokenFloat, "0o.2", "0o.2", "invalid radix point in octal literal"},
		{tokenFloat, "0o1.2", "0o1.2", "invalid radix point in octal literal"},
		{tokenFloat, "0o1E+2", "0o1E+2", "'E' exponent requires decimal mantissa"},
		{tokenFloat, "0o1p10", "0o1p10", "'p' exponent requires hexadecimal mantissa"},

		{tokenImaginary, "0o10i", "0o10i", ""},
		{tokenImaginary, "0o10e0i", "0o10e0i", "'e' exponent requires decimal mantissa"},

		// 0-octals
		{tokenInt, "0", "0", ""},
		{tokenInt, "0123", "0123", ""},

		{tokenInt, "08123", "08123", "invalid digit '8' in octal literal"},
		{tokenInt, "01293", "01293", "invalid digit '9' in octal literal"},
		{tokenInt, "0F.", "0 F .", ""}, // only accept 0-9
		{tokenInt, "0123F.", "0123 F .", ""},
		{tokenInt, "0123456x", "0123456 x", ""},

		// decimals
		{tokenInt, "1", "1", ""},
		{tokenInt, "1234", "1234", ""},

		{tokenInt, "1f", "1 f", ""}, // only accept 0-9

		{tokenImaginary, "0i", "0i", ""},
		{tokenImaginary, "0678i", "0678i", ""},

		// decimal floats
		{tokenFloat, "0.", "0.", ""},
		{tokenFloat, "123.", "123.", ""},
		{tokenFloat, "0123.", "0123.", ""},

		{tokenFloat, ".0", ".0", ""},
		{tokenFloat, ".123", ".123", ""},
		{tokenFloat, ".0123", ".0123", ""},

		{tokenFloat, "0.0", "0.0", ""},
		{tokenFloat, "123.123", "123.123", ""},
		{tokenFloat, "0123.0123", "0123.0123", ""},

		{tokenFloat, "0e0", "0e0", ""},
		{tokenFloat, "123e+0", "123e+0", ""},
		{tokenFloat, "0123E-1", "0123E-1", ""},

		{tokenFloat, "0.e+1", "0.e+1", ""},
		{tokenFloat, "123.E-10", "123.E-10", ""},
		{tokenFloat, "0123.e123", "0123.e123", ""},

		{tokenFloat, ".0e-1", ".0e-1", ""},
		{tokenFloat, ".123E+10", ".123E+10", ""},
		{tokenFloat, ".0123E123", ".0123E123", ""},

		{tokenFloat, "0.0e1", "0.0e1", ""},
		{tokenFloat, "123.123E-10", "123.123E-10", ""},
		{tokenFloat, "0123.0123e+456", "0123.0123e+456", ""},

		{tokenFloat, "0e", "0e", "exponent has no digits"},
		{tokenFloat, "0E+", "0E+", "exponent has no digits"},
		{tokenFloat, "1e+f", "1e+ f", "exponent has no digits"},
		{tokenFloat, "0p0", "0p0", "'p' exponent requires hexadecimal mantissa"},
		{tokenFloat, "1.0P-1", "1.0P-1", "'P' exponent requires hexadecimal mantissa"},

		{tokenImaginary, "0.i", "0.i", ""},
		{tokenImaginary, ".123i", ".123i", ""},
		{tokenImaginary, "123.123i", "123.123i", ""},
		{tokenImaginary, "123e+0i", "123e+0i", ""},
		{tokenImaginary, "123.E-10i", "123.E-10i", ""},
		{tokenImaginary, ".123E+10i", ".123E+10i", ""},

		// hexadecimals
		{tokenInt, "0x0", "0x0", ""},
		{tokenInt, "0x1234", "0x1234", ""},
		{tokenInt, "0xcafef00d", "0xcafef00d", ""},
		{tokenInt, "0XCAFEF00D", "0XCAFEF00D", ""},

		{tokenInt, "0x", "0x", "hexadecimal literal has no digits"},
		{tokenInt, "0x1g", "0x1 g", ""},

		{tokenImaginary, "0xf00i", "0xf00i", ""},

		// hexadecimal floats
		{tokenFloat, "0x0p0", "0x0p0", ""},
		{tokenFloat, "0x12efp-123", "0x12efp-123", ""},
		{tokenFloat, "0xABCD.p+0", "0xABCD.p+0", ""},
		{tokenFloat, "0x.0189P-0", "0x.0189P-0", ""},
		{tokenFloat, "0x1.ffffp+1023", "0x1.ffffp+1023", ""},

		{tokenFloat, "0x.", "0x.", "hexadecimal literal has no digits"},
		{tokenFloat, "0x0.", "0x0.", "hexadecimal mantissa requires a 'p' exponent"},
		{tokenFloat, "0x.0", "0x.0", "hexadecimal mantissa requires a 'p' exponent"},
		{tokenFloat, "0x1.1", "0x1.1", "hexadecimal mantissa requires a 'p' exponent"},
		{tokenFloat, "0x1.1e0", "0x1.1e0", "hexadecimal mantissa requires a 'p' exponent"},
		{tokenFloat, "0x1.2gp1a", "0x1.2 gp1a", "hexadecimal mantissa requires a 'p' exponent"},
		{tokenFloat, "0x0p", "0x0p", "exponent has no digits"},
		{tokenFloat, "0xeP-", "0xeP-", "exponent has no digits"},
		{tokenFloat, "0x1234PAB", "0x1234P AB", "exponent has no digits"},
		{tokenFloat, "0x1.2p1a", "0x1.2p1 a", ""},

		{tokenImaginary, "0xf00.bap+12i", "0xf00.bap+12i", ""},

		// separators
		{tokenInt, "0b_1000_0001", "0b_1000_0001", ""},
		{tokenInt, "0o_600", "0o_600", ""},
		{tokenInt, "0_466", "0_466", ""},
		{tokenInt, "1_000", "1_000", ""},
		{tokenFloat, "1_000.000_1", "1_000.000_1", ""},
		{tokenImaginary, "10e+1_2_3i", "10e+1_2_3i", ""},
		{tokenInt, "0x_f00d", "0x_f00d", ""},
		{tokenFloat, "0x_f00d.0p1_2", "0x_f00d.0p1_2", ""},

		{tokenInt, "0b__1000", "0b__1000", "'_' must separate successive digits"},
		{tokenInt, "0o60___0", "0o60___0", "'_' must separate successive digits"},
		{tokenInt, "0466_", "0466_", "'_' must separate successive digits"},
		{tokenFloat, "1_.", "1_.", "'_' must separate successive digits"},
		{tokenFloat, "0._1", "0._1", "'_' must separate successive digits"},
		{tokenFloat, "2.7_e0", "2.7_e0", "'_' must separate successive digits"},
		{tokenImaginary, "10e+12_i", "10e+12_i", "'_' must separate successive digits"},
		{tokenInt, "0x___0", "0x___0", "'_' must separate successive digits"},
		{tokenFloat, "0x1.0_p0", "0x1.0_p0", "'_' must separate successive digits"},
	} {
		text := []byte(test.src)
		lex := &lexer{
			text:   text,
			src:    text,
			line:   1,
			column: 1,
			tokens: make(chan token, 1),
		}
		go lex.scan()
		tok, ok := <-lex.Tokens()
		if !ok {
			if lex.err == nil {
				t.Fatal("next called after EOF")
			}
			if test.err == "" {
				t.Fatalf("unexpected error %v, expecting no error", lex.err)
			}
			err, ok := lex.err.(*SyntaxError)
			if !ok {
				t.Fatalf("unexpected error type %T, expecting *SyntaxError", lex.err)
			}
			if err.msg != test.err {
				t.Fatalf("unexpected error %q, expecting error %q", err.msg, test.err)
			}
			continue
		}
		if lex.err != nil {
			t.Fatalf("unexpected error: %q", lex.err)
		}
		if test.err != "" {
			t.Fatalf("unexpected no error, expecting error %q", test.err)
		}
		if tok.typ != test.typ {
			t.Fatalf("unexpected token %s, expecting %s", tok.typ, test.typ)
		}
		for expected := range strings.FieldsSeq(test.tokens) {
			if tok.typ == tokenEOF {
				t.Fatalf("unexpected EOF, expecting token %q", expected)
			}
			if string(tok.txt) != expected {
				t.Fatalf("unexpected token text %q, expecting %q", tok.txt, expected)
			}
			tok = <-lex.Tokens()
		}
	}
}
