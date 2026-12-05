package lexer

import (
	_ "errors"
	"os"
	"strings"
	"unicode"
)

type charType = int
const (
	charTypeOperator charType = iota // + - -> . ° x..y ...
	charTypeWhitespc                 // ' ', '\n', ...
	charTypeDelim                    //  { } [ ] ( ) ... split because makes parsing easier
	charTypeNumeric                  // checks for . specifically, or an x, an 0, (or an f?)
	charTypeString                   // special parse rule, don't split on space / different type
	charTypeSymbol                   // all others
	charTypeError                    // anything not covered by symbol
)  // CharType

type digitType = int
const (
	digitTypeBinary digitType = iota // 0b... why not twonal, like tonal? hahahahaaaa
	//digitTypeSeximal         // 0s... base 6, it's because that's why
	digitTypeOctal            // 0o...
	digitTypeDecimal          // ...
	//digitTypeDodecimal       // 0d... i always wanted base 12
	digitTypeHexadecimal      // 0x...
	digitTypeError
) // DigitType

// yes this is similar to Lexeme
// because this is something that can be replaced (lexOpt2), and lexemes may later contain other attributes
// maybe like spell check or something for treesitter?
// ive never written a treesitter parser so idk yet
// https://github.com/llvm/llvm-project/blob/main/clang/include/clang/Lex/Token.h
// this is how llvm does it, and soon they may diverge anyhow (and to keep them separate because they have different goals)
// Lexeme: be the final output to pass into the Parser / CST Generator
// Atom: be an intermediate step to the lexemes, and to try a new approach
type atom struct {
	type_    charType
	src_loc  fileloc
	src_file string
	raw_text string
}

// https://www.golinuxcloud.com/go-can-functions-be-passed-as-parameters/
// i considered doing the above, but decided against it: i don't want to have my bad habits from c carry over into go
// but it could work if i do something called "sich auf die bullscheiße einlassen"

func appendAtom(charStack []rune, file_location fileloc, atoms []atom, filepath string, cType charType) ([]atom) {
	symbol := string(charStack)
	return append(atoms, atom{cType, file_location, filepath, symbol})
}

func printAtomType(ct charType) string {
	switch ct {
	case charTypeOperator: return "charTypeOperator"
	case charTypeWhitespc: return "charTypeWhitespc"
	case charTypeDelim: return "charTypeDelim"
	case charTypeNumeric: return "charTypeNumeric"
	case charTypeString: return "charTypeString"
	case charTypeSymbol: return "charTypeSymbol"
	default: return "charTypeError"
	}
}

func lexOpt2(filepath string) ([]Lexeme, error) {
	fcons, _ := os.ReadFile(filepath)

	lexemes := []Lexeme{}
	atoms := []atom{}
	charStack := []rune{}

	file_location := fileloc{-1, 0} // so i can increment at the top of the loop i guess
    curr_file_idx := 0
    FILE_LENGTH := len(fcons)

	for curr_file_idx < FILE_LENGTH {
		file_location.X += 1
		charStack = charStack[:0]
		if false {
		} else /*OPERATOR*/ if (false) {
		} else /*WHITESPACE*/ if (unicode.IsSpace(rune(fcons[curr_file_idx]))) {
			for curr_file_idx < FILE_LENGTH && unicode.IsSpace(rune(fcons[curr_file_idx])) {
				charStack = append(charStack, rune(fcons[curr_file_idx]))
				file_location.X += 1
				if fcons[curr_file_idx] == '\n' {
					atoms = appendAtom(charStack, file_location, atoms, filepath, charTypeDelim)
					file_location.Y += 1
					file_location.X = 0
					charStack = charStack[:0]
				}
				curr_file_idx++
			}
			atoms = appendAtom(charStack, file_location, atoms, filepath, charTypeDelim)
			file_location.X += len(charStack)
		} else /*DELIMITER*/ if unicode.Is(unicode.Ps, rune(fcons[curr_file_idx])) || strings.IndexByte("<>", fcons[curr_file_idx]) >= 0 {
			// yeah i can make , but maybe i will want to implement the snake operator from brackish
			// symbol maths contains + as well, so id have to check raw
			// technically i would not need <> in the loop, but i may want to add =<< or >>= like in Haskell
			for curr_file_idx < FILE_LENGTH && (unicode.Is(unicode.Ps, rune(fcons[curr_file_idx])) || strings.IndexByte("<>", fcons[curr_file_idx]) >= 0) {
				charStack = append(charStack, rune(fcons[curr_file_idx]))
				curr_file_idx++
			}
			// now one issue is that )) is treated as a single token
			// see notes, i have not found this alone, but i knew of this bug beforehand
            // https://www.open-std.org/jtc1/sc22/wg21/docs/papers/2005/n1757.html
			atoms = appendAtom(charStack, file_location, atoms, filepath, charTypeDelim)
			file_location.X += len(charStack)
		} else /*NUMERIC*/ if unicode.IsDigit(rune(fcons[curr_file_idx])) { // so now numbers have to start with \d[.x]\d* or some bs
			// this is where the base is calculated
			base := digitTypeDecimal
			numeric_type := charTypeNumeric
			if fcons[curr_file_idx] == '0' {
				if (curr_file_idx + 2) < FILE_LENGTH {
					switch fcons[curr_file_idx + 1] {
					case 'b':
						base = digitTypeBinary
					/*
					case 's':
					    base = digitTypeSeximal
					*/
					case 'o':
						base = digitTypeOctal
					/*
					case 'd':
					    base = digitTypeDodecimal
					*/
					case 'x':
						base = digitTypeHexadecimal
					default:
						base = digitTypeError
					}
				} else {
					// this arises if the file ends in
					/*
					func main(type arg) (ret) {
					  return 0
					}
					var x = 0x
					*/
					numeric_type = charTypeError
				}
			}

			// this is where the munch is calculated
			for curr_file_idx < FILE_LENGTH && ((unicode.IsDigit(rune(fcons[curr_file_idx])) || strings.IndexByte("bsodx", fcons[curr_file_idx]) >= 0)) {
				charStack = append(charStack, rune(fcons[curr_file_idx]))
				curr_file_idx++
			}
			// this is not actually where it gets converted into a digit of the specific base here
			// based on the prefix, this is an assignment of the parse tree

			if base == digitTypeError {
				numeric_type = charTypeError
			}
			atoms = appendAtom(charStack, file_location, atoms, filepath, numeric_type)
			file_location.X += len(charStack)
		} else /*STRING*/ if fcons[curr_file_idx] == '"' && (curr_file_idx == 0 || fcons[curr_file_idx - 1] != '\\') {
			// i originally did the if stmts in reverse order because... idk i felt like it lol
			// because usually symbol becomes non trivial in my other approaches, so i wanted to see how good i can do this
			was_end_seen := false
			curr_file_idx++
			for curr_file_idx < FILE_LENGTH && was_end_seen {
				charStack = append(charStack, rune(fcons[curr_file_idx]))
				if fcons[curr_file_idx] == '"' && fcons[curr_file_idx - 1] != '\\' {
					was_end_seen = true
				}
				curr_file_idx++
			}
			string_type := charTypeString
			if !was_end_seen {
				string_type = charTypeError
			}
			atoms = appendAtom(charStack, file_location, atoms, filepath, string_type)
			file_location.X += len(charStack)
		} else /*SYMBOL*/ if unicode.IsOneOf([]*unicode.RangeTable{unicode.Letter, unicode.Pc}, rune(fcons[curr_file_idx])) {
			// https://pkg.go.dev/unicode
			// this is [a-zA-Z_][a-zA-Z0-9_]. Note to self: if i want to not let names start with _, remove Punct from the above if stmt
			// https://www.geeksforgeeks.org/go-language/arrays-in-go/
			for curr_file_idx < FILE_LENGTH && unicode.IsOneOf([]*unicode.RangeTable{unicode.Letter, unicode.Pc, unicode.Digit}, rune(fcons[curr_file_idx])) {
				charStack = append(charStack, rune(fcons[curr_file_idx]))
				curr_file_idx++
			}
			atoms = appendAtom(charStack, file_location, atoms, filepath, charTypeSymbol)
			file_location.X += len(charStack)
		} else /*ERROR*/ {
			atoms = append(atoms, atom{charTypeError, file_location, filepath, string(fcons[curr_file_idx])})
			file_location.X += len(charStack)
		}
		curr_file_idx++
	}

	atom_idx := 0
	for atom_idx < len(atoms) {
		atom_elem := atoms[atom_idx]
		println(printAtomType(atom_elem.type_), atom_elem.raw_text)
		atom_idx++
	}

    return lexemes, nil
}

