package minimumcostgoodcaption

import (
	"testing"
)

func TestMinCostGoodCaption(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caption string
		want    string
	}{
		// Explanation:
		// It can be shown that the given caption cannot be transformed into a good caption with fewer than 2 operations. The possible good captions that can be created using exactly 2 operations are:
		// "dddd": Change caption[0] and caption[2] to their next character 'd'.
		// "cccc": Change caption[1] and caption[3] to their previous character 'c'.
		// Since "cccc" is lexicographically smaller than "dddd", return "cccc".
		{"cdcd", "cccc"},
		// Explanation:
		// It can be proven that the given caption requires at least 2 operations to be transformed into a good caption. The only good caption that can be obtained with exactly 2 operations is as follows:
		// Operation 1: Change caption[1] to 'b'. caption = "aba".
		// Operation 2: Change caption[1] to 'a'. caption = "aaa".
		// Thus, return "aaa".
		{"aca", "aaa"},
		// Explanation:
		// It can be shown that the given caption cannot be converted to a good caption by using any number of operations.
		{"bc", ""},

		{"owsjeo", "sssjjj"},
		{"mibsej", "iiijjj"},
		{"ylrtdmm", "rrrrmmm"},
		{"antwfdps", "nnnnnppp"},
		{"oweaxihc", "ooohhhhh"},
		{"ekvmjhvnfscviyrvligjzayoviovvtgqaurfuiknbgmodyeeuu", "kkkjjjnnnniiivvviiiiyyyoooovvvgggrrrriiiimmmeeeuuu"},
		{"kvjxndycyketobhvvdeafyzstffynixjeraxuimmojyvgrdpjxhlvhqllcjmjwaiccyfrfywegzrcgivqxdwcyliccgfhhubuupohcqwarlpiufdismrwvyofmzpvvezwfovjjzryyemtvvwiztirkiqxxnhepsfdehgjbzoioplexjhifoleorjjfeshkmrwtrpttkyogapyvnghxgczhqaxkefjjgkdkvuedmloikzmrvouxphkxaaraymrgwekaietwxlgnxlmxlhnxgiwvd", "kkknnnyyykkkkkvvvddddttttfffjjjjeeeuuummmvvvgggppplllllljjjmmmccccffffwwwrrrgggvvvdddlllccchhhhhuuuhhhqqqqllllfffrrrwwwmmmvvvvwwwjjjjjyyyymmmvvvtttiiiixxxnnnnneeeggggooooojjjjhhhlllooofffkkkkrrrrtttooogggvvvgggggqqqkkkfffgggguuueeekkkkrrrrruuukkkaaaarrrggggeeewwwlllmmmmllliiivvv"},
		{"ntfuzycwolewiykbvnbpzhqicgajxezsaynbfkwqhmodubobzptalkwlohpyjmwqfpeatknphzsygriidyamqdmyozwmrzwfuhndtfzbwgnqophicgohgwismgljnabizdcnkqkzhmyculyupxgxuomkdphojdgadfrnfzoiwgvaaaxcbyivlamehjrmhzuknoirrajwgtazjssxdataluxsbulpfjcuvxhmtibyzgjvqybsuwjcxazfigwaedpsxtzroeexrzco", "nnnyyylllllwwwkkkkkppppgggggssssnnnfffqqqmmmmbbbtttkkkllllpppqqqeeeennnnnyyyiiiidddmmmmwwwwrrruuuhhhtttgggoooogggghhhssslllllbbbdddnnnkkkmmmuuuupppuuukkkooogggdddnnnooovvvaaacccvvvlllhhhmmmuuunnnnjjjtttjjjsssddddduuullllfffvvviiiiiyyyqqqqquuujjjfffiiidddsssttteeerrrrr"},
		{"atxupfkzehdpjearfphdqxlvgwbrhegkpqegznpdeusigsymoivrzstmagvbqpmaaxnixpvwtrvamidupmuppvkmycyjaizwqidwejzvizdqcrtdgwhstbfxdnklvwvwokdlgsddbipklruzzpqvanlyxqzltpnscrqkcpptouknbcasjtkeuaerllzqerqymtiymwubtbvrrbwnahvlofsgvqjnloilhcxlhfniiejykrtyrphcyllgqhwkyfayrjuiwtjggkuux", "tttttkkkeeejjjfffhhhqqqvvvgggggpppggggeeessssssmmmtttttgggppppaaannnvvvvtttddddppppppmmmyyyiiiwwwiiiiivvvvdddggggssssddddlllvvvvkkkllldddlllllzzzqqqlllxxxxnnnnqqqqkkkpppnnnbbbssseeeeelllqqqrrrmmmuuuubbbrrrhhhhhooogggqqqnnniiilllhhhiiiirrrttthhhlllhhhwwwfffrrrtttgggguuu"},
		{"mpewzivxfzifqzdoktgqoduxvqtirigwgcttzsbupunimkdedjyvkqlikkpcqvhxkmcouqdkinixqeknfanrniwukxjcpbqahkzbglixrjkwojyyiunzqjqclcqrlkocpgjlxmeqvpralbaizllioyqlxjtfhbjrmztdhqaxarpzkzhdzlxohenqikwoeizfmiaahslscgajgexwafhxfpzxnxcsvndxgezlyeyimclxmzgdkijcgebqpnujshsfmxskqrxtaqwbph", "mmmwwwwwffffooookkkooovvvqqqqgggggtttssspppkkkdddvvvlllkkkpppvvvkkkqqqiiinnnnfffffnnnnuuuujjjbbbkkkggggrrrkkkkyyyuuuqqqcccoooooggglllllqqqqaaaalllllooootttffffrrrrhhhaaarrrhhhhxxxhhhnnnoooiiiiiiaaassscccgggwwwffffxxxnnnssseeeeyyyiiilllxxxiiiiiccccpppssshhhqqqqqtttqqqhhh"},
	} {
		if got := minCostGoodCaption(tc.caption); got != tc.want {
			t.Fatalf("minCostGoodCaption(%q) = %q, want %q", tc.caption, got, tc.want)
		}
	}
}
