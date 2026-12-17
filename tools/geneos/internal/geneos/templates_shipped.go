/*
Copyright © 2026 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package geneos

// shippedTemplates lists the SHA-256 checksums of every version of the
// component templates that has been shipped, by template file name,
// including the current versions. A template on disk with one of these
// checksums is an unmodified default and is replaced by the current
// default when it is not the same. See UpgradeTemplates.
//
// When a template is changed, add the checksum of the new version; a
// test fails until it is listed. The list was first built from the git
// history with:
//
//	git log --follow --format=%H --name-only -- PATH | awk NF | paste - - |
//	while read c p; do git show "$c:$p" | sha256sum; done
var shippedTemplates = map[string][]string{
	"floating.setup.xml.gotmpl": {
		"370931e86fee040230a0a761c23a68f8aa6f32b93ba861edbc8c2afec2b02952",
		"5b7980e92d176cdf15966c02ad9ae6acd054633df42aab8295e24813229e7a33",
		"e27740695b773761f2ba2463933cd6e017ef3d4275b2155fa0508a409e869723",
		"ec2eec2217b1a3700a8807a41122cd2310f102fb647d4b447a9ee49248a2bff6",
	},
	"gateway-instance.setup.xml.gotmpl": {
		"330da7d084a3ed6ec644aa119c1cce9a67fb87b519c68852580023085ab6ca9a",
		"57642c6ba479ad6de11e36292df52b83072eb6344bb631b2b1db02d91f73ed93",
		"58edfeab56cb41136678d3709932d561677aea13e5c1009347ef2c900ac9a9e6",
		"5aa4e6f425adb98ddd197b2af0e947ebe834f568f7910aafa33486b6fe48465b",
		"70f95de404fe31830bf7d569de6221f301d8f81adb45255823b20f9b023e758e",
		"9aafd248a498735eb894c366278769f7e89fd5b116f05bb16418c08a30458b48",
		"ab478c89ef605ba9f1c1055b0f9d91478898a104d4d83e8667aa32f6c188b6dd",
		"bb6e60671e836a06deea8faee91563ff315ba9fe82bd2d7bd25e66a292a6633c",
		"c18854cf911158462f2e4af77ec02153f8bf5dd16d2962f29081ca27bf235f84",
		"cfb68935786124c17e7755a327c63c8e727943bae44d7dbae9f31f80a3acee99",
		"d92545daa7dfe9b71ee14f146449c03507e7ab96a15e22c8e049ad2663f54cd4",
		"e82ae7d4a513e34da2a40d14b3d82a3c62aea0eb23995c9fcfd8a562f0971fe3",
	},
	"gateway.setup.xml.gotmpl": {
		"104897d7f144c960bb04682b03b664027b9ae4d2d1a678aba7b696f42de44397",
		"394d7f28630409b4aecbacc971da6bc142b6aaa10aeb51e1b3b541a448689c49",
		"8602f187790f2e8093c7c9f84a14687e2e6f39691cd0371c6288e456529c2d76",
		"916b112ad9080dcf278862907f3d25648976df2c535f12027cb33078f7892eed",
		"94f3597bf88f88afe2ce25f5449394dc33ae53424bb4eef2afa693102cca025c",
		"97803bccdea32417b398d0d227ae6356484b82ff9764baece173f03dceda018b",
		"a4cb373c4147bfd3d09d2993f3c85e2b374dffdb136265d294c3541188560e8e",
		"d513e34a0ba276b35a36a58234be4c9952be4351ef278b57d6d2304f988576bf",
	},
	"router-config.yaml.gotmpl": {
		"ed71e79e97c4a237eba42b7c204b767826b88a73cff69bcec3d1a5370fa8d349",
		"f837b9e1e06727f7f7398aab4e21392a89540c8eb73e7540feb41cd4233bcd65",
	},
	"san.setup.xml.gotmpl": {
		"17b3f53eafd4033726e0e30baa542e457fae7b649649ee36538b57928ba407da",
		"1ef918643ceb1a24e38f3248149b9fec38b4b36aba188911cddef2253ba9ef42",
		"581899d70423b744d07648a52b2a8f5a94e01760dc3e6e918f97cc5b4df86671",
		"61c190770dc618eff88254410947ddb38ad25378e88f3bf52ab513453b15d85c",
		"83c8f8e18001506b826c6f638fe2afc7658c967fee45916f93e702e8b4eab46d",
		"8d55723d1ac2f788ea071f53499e0023a5a912306ef62727c8787899f1f67d48",
		"a1a7408b66b987bff4548c0c3a5a24466a7764e6f57c2d0fec3a3d343b1b2eb1",
		"acf4d340b3b8eb73380f148a3250eddb8fbf8fc79b75c1d8e755a90179141d9c",
		"b043c539435ebecaafe8908b91126de0e24ad964c37d65ae06d7252c43218297",
		"bc00c3190eed6347661b096cad16aa997ccc3fae34be89a72d59571bb2d56deb",
	},
}
