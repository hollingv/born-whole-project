# Changelog
All notable changes to this project will be documented in this file. See [conventional commits](https://www.conventionalcommits.org/) for commit guidelines.

- - -
## v0.61.0 - 2026-12-25
#### Features
- (**ui**) use hyperlinks instead of confusing blue button links - (334a4d7) - hollingv

- - -

## v0.60.0 - 2026-12-02
#### Features
- (**for-parents**) include 'Learn more from ...' on each section - (564e735) - hollingv
- (**key-facts**) add American Circumcision movie - (19a660a) - hollingv
- (**organization**) add the ContactUsURL - (acfc5c2) - hollingv
- (**ui**) add simple text about waiting to for-parents.html - (3c7a2e8) - hollingv
- (**ui**) make video preview about 30% smaller on key-facts.html - (c0e9bb4) - hollingv
#### Refactoring
- (**organizations**) remove hyphens from org ID fields - (b52994d) - hollingv

- - -

## v0.59.0 - 2026-11-28
#### Features
- (**organizations**) add The Case to Wait.org - (5e15ea0) - hollingv
- (**seo**) add per-page og:title overrides - (bb00fbd) - hollingv
- (**seo**) add 'circumcision' keyword to page title tags - (befc972) - hollingv
- (**seo**) add robots.txt - (a8ed7df) - hollingv
- (**seo**) generate sitemap.xml at site-build time - (432632e) - hollingv
- (**seo**) add per-page meta description to all pages - (f3cfdc9) - hollingv
#### Tests
- (**Makefile**) remove the github lychee tests (network errs common) - (22782c4) - hollingv
#### Refactoring
- (**site**) combine 2 maps into 1 - (a75ffa6) - hollingv

- - -

## v0.58.0 - 2026-11-28
#### Features
- (**ci**) place the APP_BUILD_TIME on the about page - (9a01f45) - hollingv
- (**css**) youtube-shorts row color and highlighting - (555795b) - hollingv
- (**kb**) add 'Category' to every youtube short transcript file - (f646f28) - hollingv
- (**kb**) clean up all youtube short transcript text - (a8a24c5) - hollingv
- (**ui**) group YouTube Shorts by topic with category navigation - (41bd064) - hollingv
- (**ui**) use the same row style on org-social page as on yt-shorts - (273d63d) - hollingv
- (**ui**) transcript text now bold on youtube-shorts page - (37f356e) - hollingv
- (**ui**) increase the diameter of the + button on youtube-shorts - (4714b53) - hollingv
- (**ui**) set transcript panel background to pale yellow on YouTube Shorts page - (57c836b) - hollingv
- (**ui**) add hover tooltips to video thumbnail and transcript toggle on YouTube Shorts page - (4b8b7dd) - hollingv
- (**ui**) expand text at top of for-parents.html page - (1f2b9a1) - hollingv
- (**ui**) put '+' button in it's own cell on yt-shorts page - (60dbc6e) - hollingv
- (**ui**) Use Eric Clopper image on attorney-clopper page - (45917ad) - hollingv
- (**ui**) focus on 'For Parents' with new landing page - (4fb6969) - hollingv

- - -

## v0.57.0 - 2026-11-17
#### Features
- (**news**) add the Oregon Plaintiff's Notice of Appeal - (9a25b54) - hollingv
- (**organization**) configure Jenna McClelland overview page - (f1d7008) - hollingv
- (**organizations**) update with jenna mcclelland feedback - (2a5d7de) - hollingv
- (**organizations**) add Genital Autonomy Collective - (ef570e9) - hollingv
- (**ui**) organizations can have an overview page - (ca43c04) - hollingv
- (**ui**) relocate the APP_TAG information - (67e9938) - hollingv
- (**ui**) remove the About Genital Cutting page - (2e084a6) - hollingv
#### Bug Fixes
- (**ui**) footer has version after BORN WHOLE - (898ee3e) - hollingv
#### Refactoring
- (**css**) organize the css file with TOC - (9001568) - hollingv
- remove dead image pots.png - (8644a61) - hollingv

- - -

## v0.56.0 - 2026-11-11
#### Features
- (**ui**) remove the grid layout of yt shorts and favor only list - (1fb3da3) - hollingv
#### Bug Fixes
- (**ui**) keep left margin consistent on grid/list clicks - (b2433c0) - hollingv

- - -

## v0.55.0 - 2026-11-10
#### Features
- (**bwctl**) remove [music] when grabbing transcripts - (0f9c425) - hollingv
- (**bwctl**) add --since <YYYY-MM-DD> switch - (86744e3) - hollingv
- (**kb**) update Atty Clopper transcripts --since 2026-04-01 - (dea0239) - hollingv
- (**organizations**) remove nocirc site since appears un-maintained - (288b03f) - hollingv
- (**ui**) transcript font is italic and opens 10% to the right - (f2e8a7a) - hollingv
- (**ui**) close the '+' click if any other click happens - (b1acf9a) - hollingv
- (**ui**) add grid/list toggle and transcript expansion to YT Shorts page - (e8133af) - hollingv
- (**ui**) implement grid/list switching on resources page - (9bc4479) - hollingv
#### Bug Fixes
- (**bwctl**) create exclude list of yt video IDS - (972c748) - hollingv
- (**harvest**) silence false-positive date-parse warnings for BSM campaign titles - (8d6f3bd) - hollingv
- (**kb**) remove [music] from existing attyClopper transcripts files - (b5fcbda) - hollingv
- (**organizations**) remove the kb associated with nocirc - (10d050e) - hollingv
- (**ui**) align the yt short titles with video images in list layout - (b03c215) - hollingv
- (**ui**) restore blue buttons to organizations-social html - (a185716) - hollingv
- (**ui**) add blue buttons to toc via styles.css - (dc437d0) - hollingv
#### Miscellaneous Chores
- (**revert**) implement grid/list switching on resources page - (8c3da5c) - hollingv

- - -

## v0.54.0 - 2026-11-09
#### Features
- (**bwctl**) add bwctl yt-shorts command - (e570f37) - hollingv
- (**get-involved**) added color coded 'ways to help' hierarchy - (e701173) - hollingv
- (**kb**) add harvested youtube shorts transcripts - (74d090f) - hollingv
- (**kb**) harvested new yt shorts with transcripts - (992e71d) - hollingv
- (**kb**) reply box only for reply text - (5007fb0) - hollingv
- (**kb**) replace rotating questions and make replies natural - (987325c) - hollingv
- (**kb**) bundle the kb files to minimize the cloudflare subrequests - (1de11de) - hollingv
- (**kb**) ensure the kb replies have paragraphs - (0006a67) - hollingv
- (**kb**) add more atty clopper transcripts and harvested shorts - (db8a6ea) - hollingv
- (**kb**) add many more Atty Clopper yt transcripts - (6361ff2) - hollingv
- (**kb**) Ask Attorney Clopper form and associated KB querying - (a136247) - hollingv
- (**kb**) add about a dozen yt transcripts - (eec3d72) - hollingv
- (**organizations**) relocate Foregen to the 'medical' org type - (684925e) - Your Name
- (**ui**) include link to youtube shorts on attorney-clopper page - (ac891e7) - hollingv
- (**ui**) convert Our Mission to FAQ-style question on About page - (dc84724) - hollingv
- (**ui**) merge About This Site FAQ into About page, remove faq-site page - (38d8781) - hollingv
- (**ui**) move Ask Attorney Clopper to top of Resources dropdown - (1998213) - hollingv
- (**ui**) move FAQ pages under About dropdown, remove FAQ nav item - (cc49f1e) - hollingv
#### Bug Fixes
- (**ui**) add white text box to enclose "AI" replies - (c0bc7f9) - hollingv
- (**ui**) remove redundant 'About' headers - (a43f762) - hollingv
- (**ui**) remove duplicate About This Site nav entry - (0c3fa0a) - hollingv
- (**ui**) add white reply box to Ask Attorney Clopper page - (6b13eef) - hollingv
- (**ui**) rename Ask Attorney Clopper page to avoid Cloudflare function URL collision - (d061e9a) - hollingv
#### Documentation
- (**get-involved**) remove the 'No build tools' - (9497650) - hollingv
- add 'video transcripts' to how AI works - (ebb3416) - hollingv
- remove 'no hallucination' from the Ask pages - (cdf8030) - hollingv
#### Refactoring
- (**data**) move Our Mission into SiteFAQItems in faq.go - (029eb77) - hollingv

- - -

## v0.53.1 - 2026-10-28
#### Bug Fixes
- (**ui**) the organization-social page mobile browser issue - (7fd296a) - hollingv

- - -

## v0.53.0 - 2026-10-28
#### Features
- (**organizations**) add all social media URLs - (332e453) - hollingv
- (**ui**) add Organizations by Social Media page - (4399ef4) - hollingv
- (**ui**) use svg images for all social media sites - (9be0269) - hollingv
- (**ui**) introduce empty social links into organization cards - (930b15e) - hollingv
- (**ui**) update md files with future json events protocol - (a59a928) - hollingv
#### Bug Fixes
- (**ui**) use 'List by Social Media' and indent the html - (d8abe87) - hollingv

- - -

## v0.52.0 - 2026-10-27
#### Features
- (**ci**) harvested files now in git - (f419181) - hollingv
- (**organizations**) add Jenna McClelland circumcision researcher - (fc15c03) - hollingv
- (**resources**) add 'Elephant in the hospital' video - (0b03a4c) - hollingv
- (**ui**) improved wording of key-facts page - (a95015e) - hollingv
- (**youtube**) strip out non-ascii and html encoding - (a34b757) - hollingv

- - -

## v0.51.0 - 2026-10-25
#### Features
- (**organizations**) add foregen organization - (e9acc32) - hollingv
- (**organizations**) add cockfight organization - (4bca075) - hollingv
- (**ui**) Restucture the resources.html page and nav dropdowns - (0212af1) - hollingv

- - -

## v0.50.0 - 2026-10-19
#### Features
- (**organizations**) add the Little Images organization - (5ca6d4c) - hollingv
- (**organizations**) add all known ContactUsUrl for orgs - (bfb6b9e) - hollingv
- (**organizations**) add The Intactivist Circle org - (2062fda) - hollingv
- (**ui**) reworked 2 FAQs to be their own drop-downs - (2ff352b) - hollingv
- (**ui**) use 6 buttons on the org cards - (f3cfa47) - hollingv
- (**ui**) add ContactUsUrl field to cards - (c920bb1) - hollingv
#### Bug Fixes
- (**Makefile**) relocate bwctl from dist to root to not deploy - (60736cc) - hollingv
#### Documentation
- add godoc comments to source files - (2680f72) - hollingv
- updated Whitepaper with current functionality - (df9e8e2) - hollingv

- - -

## v0.49.0 - 2026-10-15
#### Features
- (**events**) remove expired IG event - (cecf4b7) - hollingv
- (**harvest**) add switch for events/youtubeshorts - (e64aa1d) - hollingv
- (**ui**) dim expired events and add org URL - (4b570d0) - hollingv
- (**ui**) organize events on home page by org - (73adf4f) - hollingv
- (**ui**) add 'site' faq with appropriate links - (0a622ed) - hollingv
#### Bug Fixes
- (**kb**) remove double 'kb' for local kb paths - (694ae89) - hollingv
#### Refactoring
- (**css**) reorganize and remove dead code - (be2c5b9) - hollingv
- (**events**) use a true Date field for events - (a8d848d) - hollingv
- (**harvest**) rename all 3 harvested json files - (d92682d) - hollingv
- (**js**) rename ask.js to be more descriptive - (018b327) - hollingv

- - -

## v0.48.0 - 2026-10-09
#### Features
- (**Makefile**) create softlink to bwctl on 'make init' - (8bf1ecb) - hollingv
- (**Makefile**) add site-build which depends on build - (9ee84c3) - hollingv
- (**events**) BSM events parsed and placed on home and events - (80bd33e) - hollingv
- (**harvest**) add --days option to the harvest command - (ec820eb) - hollingv
- (**kb**) add harvested youtube shorts - (89c2766) - hollingv
- (**organizations**) add NOCIRC of Michigan - (3e52117) - hollingv
- (**ui**) surface the events onto home page - (1653763) - hollingv
#### Bug Fixes
- (**CONTRIBUTING**) bring doc up to date - (d0144a1) - hollingv
#### Refactoring
- remove dead code toc.js - (12dcdc9) - hollingv
- move all harvested data from site/ to dist/ - (b29c2ad) - hollingv

- - -

## v0.47.0 - 2026-10-07
#### Features
- (**ui**) relocate tagline from footer to About - (13bc5df) - hollingv
#### Bug Fixes
- (**ui**) nav bar properly works on mobile and desktop - (45a7928) - hollingv

- - -

## v0.46.0 - 2026-10-06
#### Features
- (**ui**) upgrade the nav bar to use button - (abc313e) - hollingv
#### Refactoring
- (**ci**) remove dead code - (c6e56a2) - hollingv

- - -

## v0.45.0 - 2026-10-06
#### Features
- (**ci**) Declare IS_RELEASE_TAG and use in ci.yaml - (002a1a4) - hollingv

- - -

## v0.44.0 - 2026-10-06
#### Features
- (**organizations**) remove pots inadvertently added - (e2f4ce5) - hollingv
#### Tests
- test internal integrity of organization's events, etc - (15b8639) - hollingv

- - -

## v0.43.0 - 2026-10-02
#### Features
- (**ci**) check app-tag for startsWith v explicitly - (a86d5c1) - hollingv

- - -

## v0.42.0 - 2026-10-01
#### Features
- (**ci**) only deploy from main if the code is tagged - (97665d4) - hollingv

- - -

## v0.41.0 - 2026-10-01
#### Features
- (**Makefile**) check for branch being main OR 'HEAD' - (30b1553) - hollingv

- - -

## v0.40.0 - 2026-10-01
#### Features
- (**Makefile**) use both follow and tags - (868a8ac) - hollingv

- - -

## v0.39.0 - 2026-10-01
#### Features
- (**Makefile**) remove v* from on: push: - (61d74dc) - hollingv

- - -

## v0.38.0 - 2026-10-01
#### Features
- (**Makefile**) now use --follow-tags again - (c91f158) - hollingv

- - -

## v0.37.0 - 2026-10-01
#### Features
- (**Makefile**) ensure the MAIN_BRANCH is defined - (8d0f423) - hollingv

- - -

## v0.36.0 - 2026-10-01
#### Features
- (**ci**) use --tags instead of --follow-tags - (588a11b) - hollingv

- - -

## v0.35.0 - 2026-10-01
#### Features
- (**ci**) include v* as a push criteria 'on' event - (b3bcdea) - hollingv

- - -

## v0.34.0 - 2026-10-01
#### Features
- (**ci**) use --follow-tags to push instead of 2 pushes - (eadc0ee) - hollingv

- - -

## v0.33.0 - 2026-10-01
#### Features
- (**faq**) add 'What is circumcision' - (2e524be) - hollingv
#### Bug Fixes
- (**Makefile**) add -e to ensure proper error handling - (47affae) - hollingv

- - -

## v0.32.0 - 2026-10-01
#### Features
- (**kb**) enrich kb files with circumcision and genital integrity terminology - (774b582) - hollingv
- (**organizations**) update the bsm thumbnail for resolution - (c7698d5) - hollingv
- (**organizations**) add 'Saving Our Sons' - (a171028) - hollingv
#### Documentation
- minor updates to the readme to reflect project state - (e157ee4) - hollingv
#### Miscellaneous Chores
- (**version**) v0.32.0 - (19c942d) - hollingv
- (**version**) v0.32.0 - (1d122d0) - hollingv

- - -

## v0.32.0 - 2026-10-01
#### Features
- (**kb**) enrich kb files with circumcision and genital integrity terminology - (774b582) - hollingv
- (**organizations**) update the bsm thumbnail for resolution - (c7698d5) - hollingv
- (**organizations**) add 'Saving Our Sons' - (a171028) - hollingv
#### Documentation
- minor updates to the readme to reflect project state - (e157ee4) - hollingv
#### Miscellaneous Chores
- (**version**) v0.32.0 - (1d122d0) - hollingv

- - -

## v0.32.0 - 2026-10-01
#### Features
- (**kb**) enrich kb files with circumcision and genital integrity terminology - (774b582) - hollingv
- (**organizations**) update the bsm thumbnail for resolution - (c7698d5) - hollingv
- (**organizations**) add 'Saving Our Sons' - (a171028) - hollingv

- - -

## v0.32.0 - 2026-10-01
#### Features
- (**kb**) add glossary of terminology and revise org summaries - (f90b077) - hollingv

- - -

## v0.31.0 - 2026-10-01
#### Features
- (**harvest**) add new youtube shorts harvested - (ced0ed2) - hollingv
- (**organizations**) add giaw capital bldg image - (c21ec47) - hollingv
- (**organizations**) add giaw as an org AND event - (73826cd) - hollingv
- (**ui**) events button enabled if URL present - (003ad52) - hollingv

- - -

## v0.30.2 - 2026-10-01
#### Bug Fixes
- (**Makefile**) restore the double push release process - (6d3fe88) - hollingv

- - -

## v0.30.1 - 2026-10-01
#### Bug Fixes
- (**ci**) app-tag is 1 back from correct - (6e14e17) - hollingv

- - -

## v0.30.0 - 2026-10-01
#### Features
- (**ci**) add diagnostic print of app-tag in Makefile - (cca0387) - hollingv

- - -

## v0.29.0 - 2026-10-01
#### Features
- (**ci**) put back original ci.yaml - (d917af8) - hollingv

- - -

## v0.28.0 - 2026-09-30
#### Features
- (**ci**) remove the v* - (4a317f0) - hollingv

- - -

## v0.27.0 - 2026-09-30
#### Features
- (**Makefile**) revert back to the double push - (22dd5ca) - hollingv

- - -

## v0.26.0 - 2026-09-30
#### Features
- (**ci**) use tags: v* in the on event - (5a0a0a5) - hollingv

- - -

## v0.25.0 - 2026-09-30
#### Features
- (**Makefile**) use --tags instead of --follow-tags - (9e60c35) - hollingv

- - -

## v0.24.0 - 2026-09-30
#### Features
- (**organization**) add POTS image - (10d3f57) - hollingv
- (**organization**) add Hegemon Media site/org - (18f05ac) - hollingv
- (**organizations**) add some featured donation campaigns - (3625b1a) - hollingv
- (**ui**) make all org card buttons work consistently - (cee45ff) - hollingv
- (**ui**) add donate page with featured campaign functionality - (fef5cf7) - hollingv
- (**ui**) relocate news and events into Organization drop down - (040ee11) - hollingv
#### Continuous Integration
- Only deploy tags and only from main - (2c6c269) - hollingv
#### Refactoring
- (**organizations**) Create a map and lookup function - (fcd32fa) - hollingv

- - -

## v0.23.0 - 2026-09-29
#### Features
- (**kb**) regenerate kb manifest file to include static kbs - (0abaf36) - hollingv

- - -

## v0.22.1 - 2026-09-29
#### Bug Fixes
- (**ui**) adjust spacing between Ask and input field - (e801128) - hollingv

- - -

## v0.22.0 - 2026-09-29
#### Features
- (**kb**) improved example questions for KB query - (0c67bb2) - hollingv
- (**ui**) improved layout of home Ask AI section - (a9b2944) - hollingv

- - -

## v0.21.0 - 2026-09-29
#### Features
- (**ui**) add 'Beginners' section to get-involved - (0ed7fcd) - hollingv
#### Miscellaneous Chores
- (**Makefile**) reduce code duplication in the preview targets - (72c976c) - hollingv

- - -

## v0.20.1 - 2026-09-24
#### Bug Fixes
- (**ui**) adjust home-layout to keep footer at bottom - (5a351cc) - hollingv

- - -

## v0.20.0 - 2026-09-24
#### Features
- (**Makefile**) align version number in version-preview - (a98b3ba) - hollingv
- (**Makefile**) ensure docker service is installed and running - (e0ce015) - hollingv
- (**Makefile**) add docker installation to init target - (359177c) - hollingv
#### Refactoring
- (**css**) reorganize the css to have toc and sections - (099ce2c) - hollingv

- - -

## v0.19.0 - 2026-09-23
#### Features
- (**ui**) include github discussions social media links - (0e59a5e) - hollingv

- - -

## v0.18.0 - 2026-09-23
#### Features
- (**get-involved**) updated to reflect static KB pages vs harvesting - (ecff7cf) - hollingv

- - -

## v0.17.0 - 2026-09-22
#### Features
- (**harvest**) change harvest to remove spurious elements - (d43b26a) - hollingv
- (**kb**) static files for all orgs - (a281736) - hollingv
- (**kb**) step 1 to create static kb files - (2a39545) - hollingv
- (**orgs**) add new KBURL for DOC - (5f07440) - hollingv
#### Bug Fixes
- (**ai**) increase response limit to 1024 - (a34ab58) - hollingv
- (**ask**) properly cite the source organization - (266493d) - hollingv
- (**harvest**) add appropriate spaces to the kb files - (41b2b72) - hollingv
- (**ui**) updated wording on the index html - (a4790fb) - hollingv
- (**ui**) adjust spacing on footer words - (99d4feb) - hollingv
- update site name to be the DNS 'bornwhole.org' - (87b6fb5) - hollingv
#### Documentation
- (**contributing**) kb should be summaries not verbatim - (d18d336) - hollingv
- update whitepaper with current project state - (ee92f2a) - hollingv
#### Tests
- (**bwctl**) ensure kb txt files have valid Source URL - (6b24381) - hollingv

- - -

## v0.16.0 - 2026-09-22
#### Features
- (**bwctl**) add bwctl harvest 'list' subcommand - (38f818e) - hollingv
- (**bwctl**) harvest only KBURLs nothing else - (bb161f9) - hollingv
- (**kb**) add clearer text creation in harvest commmand - (1b83d3d) - hollingv
- (**ui**) Replace link to contribute.html with get-involved.html - (64326ac) - hollingv
- (**web**) add shared head-og template partial for favicon and Open Graph tags - (19ee11f) - hollingv
#### Bug Fixes
- (**kb**) remove timestamp from kb files for git clarity - (dca90f8) - hollingv
- (**kb**) remove low-quality KBURLs from organizations - (8ca8688) - hollingv
- delete dead file bic_logo.webp - (935feb2) - hollingv

- - -

## v0.15.0 - 2026-09-20
#### Features
- (**ui**) add 'News' section with IG entry - (4d0354a) - hollingv

- - -

## v0.14.0 - 2026-09-20
#### Features
- (**Makefile**) add 'testing' section - (d325f4b) - hollingv
- (**get-involved**) add task description to update KBURLs - (e5e9e11) - hollingv
- (**kb**) add harvested org into knowledge base - (6427524) - hollingv
- (**mission**) add mission statement to About page - (68ea47c) - hollingv
- (**nav**) Change wording to align with Intact Global's - (17ce3cb) - hollingv
- (**organizations**) add Prevail Over The System - (978bffd) - hollingv
- (**ui**) change Born Whole footer to be link to Home - (06d5eca) - hollingv
- (**ui**) simplify wording of home page - (89545f0) - hollingv
- (**ui**) add 'Disclaimers' page and links - (e5371d9) - hollingv
- (**ui**) add octocat github thumbnail - (3976afa) - hollingv
- (**ui**) reconcile CONTRIBUTE.md and get-involved.html - (b4210e9) - hollingv
- (**ui**) replace 'Ask' with 'Ask the knowledge base' - (54826e3) - hollingv
- (**ui**) use the same blue button toc for resources pg - (6702187) - hollingv
#### Bug Fixes
- (**ui**) reorder the resources section put devs at bottom - (0576aae) - hollingv
#### Tests
- (**Makefile**) lychee to test links in get-involved.html - (6942ee0) - hollingv
- (**unit**) remove KBURLs check and add org key check - (e0afe2c) - hollingv

- - -

## v0.13.0 - 2026-09-19
#### Features
- (**ui**) organize toc on the org page with buttons - (da02b4e) - hollingv
- (**ui**) reorg the get-involved pg to use toc at top - (17b9c55) - hollingv
- add Get Involved page and rename nav entry - (0dd061c) - hollingv
#### Bug Fixes
- (**css**)  top nav styles are now scoped to 'nav.site-nav' - (bef9d90) - hollingv

- - -

## v0.12.0 - 2026-09-19
#### Features
- (**Makefile**) add categories to the target - (70c710a) - hollingv
- (**kb**) new kb url and update with harvesting - (7af0911) - hollingv
- (**organizations**) add Blood Stained Men org and links - (21062b8) - hollingv
- (**ui**) add donate buttons and urls to organizations - (d798afc) - hollingv
- (**ui**) adjust wording to include 'forced' - (bcc7b94) - hollingv
- (**ui**) add org image column to Events page - (a31da73) - hollingv
- (**ui**) add link to IGs fact sheet to the Resources Page - (893880c) - hollingv
- (**ui**) improved drop down appearance on nav bar - (418667b) - hollingv
#### Bug Fixes
- (**lychee**) use offline mode to be explicit for cicd - (5838242) - hollingv
- (**ui**) minor tense change of 'protect' - (ad4b8ac) - hollingv

- - -

## v0.11.0 - 2026-09-12
#### Features
- (**Makefile**) test-links runs with test-integ-local - (98e8b65) - hollingv
- (**ui**) add Events page with Sep 14 Portland event - (d372ecf) - hollingv
- (**ui**) add subtitle 'Protecting all children...' to nav - (7bfd746) - hollingv
- (**ui**) improved brand thumbnail with sparkles - (67816af) - hollingv
- lychee link checker via docker; wire repoName into contribute - (9865be9) - hollingv
#### Bug Fixes
- (**ci**) change BIC to BWP prefix in the ci.yaml - (a84c69c) - hollingv
- (**env**) change BIC* to BWP* env variables - (0537c17) - hollingv
- (**hooks**) add -e to scripts to ensure proper fails - (bcb8b36) - hollingv
- (**msg**) change BIC to BWP in the error message - (ee34bcf) - hollingv
- (**organizations**) correct the urls for lychee and org cards - (7f50a7b) - hollingv
#### Documentation
- (**md**) move technical details from readme to CONTRIBUTING - (6fdda3d) - hollingv
- add CONTRIBUTING.md and adjust project name in md files - (603c396) - hollingv
#### Miscellaneous Chores
- (**deps**) bump golang.org/x/net - (f911bdc) - dependabot[bot]

- - -

## v0.10.0 - 2026-09-09
#### Features
- (**seo**) add faqs for SEO optimization - (8e3c45d) - hollingv

- - -

## v0.9.0 - 2026-09-09
#### Features
- (**kb**) update intaction circumcision facts - (b6508d0) - hollingv

- - -

## v0.8.0 - 2026-09-09
#### Features
- (**ui**) add AI prompt to Resources page - (ccfe5ec) - hollingv

- - -

## v0.7.0 - 2026-09-09
#### Features
- (**Makefile**) use the SITE_NAME extracted from config.go - (cc12399) - hollingv
- (**build**) place all generated files into TARGET_DIR=dist - (8ddc5e1) - hollingv
- (**cli**) rename cli tool and all directories to 'bw' - (2872b42) - hollingv
- (**cli**) rename gacli to bictl - (52f90e0) - hollingv
- (**kb**) update the kb with 'bictl harvest' - (81acfe0) - hollingv
- (**kb**) update kb for intaction and nocirc - (31154b4) - hollingv
- (**kb**) harvest latest info from remote sites - (d19aad6) - hollingv
- (**organizations**) add thumbnail images to org page - (9bfbc33) - hollingv
- (**ui**) relocate version string to below brand name on header - (4f94166) - hollingv
- (**ui**) organization cards have buttons along bottom - (a5118f4) - hollingv
- (**ui**) Use clearer 'genital cutting' language - (941f598) - hollingv
- (**ui**) change verbiage around genital cutting - (9822bab) - hollingv
- (**ui**) add drop down menu for parents and intactivists - (ddab487) - hollingv
- (**ui**) collapse mission and about pages - (6af24d1) - hollingv
- (**ui**) add IntactGlobal thumbnail image - (4dfbc2b) - hollingv
- (**ui**) add the brand-logo to the nav bar - (78c8fec) - hollingv
- (**ui**) render the Sources one per line - (d53e63d) - hollingv
- (**ui**) place footer always at the bottom - (413281b) - hollingv
- (**ui**) increase font on the header links - (97b4dd5) - hollingv
#### Bug Fixes
- (**kbextract**) add tags for proper extraction of legal kb - (81987ad) - hollingv
- (**organization**) adjust Intact Global news to be /press - (3f96416) - hollingv
- (**ui**) remove example question about choice - (9fcaabc) - hollingv
#### Tests
- add unit tests to eliminate no-test-file warnings - (1063e3e) - hollingv
#### Refactoring
- change 'bodily integrity commons' to 'born whole' - (5c6bcad) - hollingv

- - -

## v0.6.0 - 2026-08-11
#### Features
- (**Makefile**) add 'whitepaper' target - (412d48b) - hollingv
- (**bictl**) add --source switch to the 'harvest' command - (351e085) - hollingv
- (**ui**) add hyperlinks to the sources returned by ai query - (a69acce) - hollingv
- (**ui**) remove version from hamburger drop-down - (cf5cd82) - hollingv
- (**ui**) create better footer for all pages with siteName - (f4de045) - hollingv
- (**ui**) site background is pale purple - (950fd83) - hollingv
- add utility script to create pdf from md - (5bb3d43) - hollingv
- change the kb-build command to harvest - (77e8d27) - hollingv
#### Documentation
- improved whitepaper for submission - (225cbc8) - hollingv
- add README-whitepaper.md - (84903c8) - hollingv
- add a project overview page - (c03526d) - hollingv
#### Refactoring
- (**kb.go**) rename to harvest.go and associated renames - (e5cc5ec) - hollingv
- (**packages**) top level dir is commands and helpers - (8e3ded8) - hollingv
- (**styles.css**) add --brand-size to :root in styles.css - (0b86dca) - hollingv
- organize and document the styles.css - (1dde4a0) - hollingv

- - -

## v0.5.0 - 2026-08-09
#### Features
- (**Resources**) add sections, toc and 'top' button - (d940b8c) - hollingv
- (**kb**) add concurrency to the kb-build command - (2a2ffe6) - hollingv
- (**ui**) add toc and 'top' button on organizations.html.tmpl - (823c9ca) - hollingv
- (**ui**) consistent white color on all pages - (b046eb9) - hollingv
- add 'status' command to show state of all needed env vars - (a8178ca) - hollingv
- add youtube shorts to resources page - (fe3608f) - hollingv
- introduce 'how to submit' your organization - (229327a) - hollingv
#### Bug Fixes
- (**ci.yaml**) replace problematic projectPrefix - (ca213e1) - hollingv
- (**ci.yaml**) ensure 3 env vars are avail to all steps - (bc46cd1) - hollingv
#### Documentation
- (**index**) fix wording about consent - (391aa12) - hollingv
#### Tests
- add check of resources page - (f3e1a04) - hollingv
#### Refactoring
- (**ask.js**) extract functions to simplify - (e293f73) - hollingv
- (**ci.yaml**) simplify the deployment steps - (617d194) - hollingv
- (**kb.go**) create new package for helper functions - (0f9efa4) - hollingv
- extract server.go into new files in the main package - (6b54a72) - hollingv
- remove dead code and add comments and refactorings - (a015f26) - hollingv
- introduce projectPrefix as constants and rename env vars - (712b9c3) - hollingv

- - -

## v0.4.0 - 2026-08-07
#### Features
- (**UI**) make hero image smaller by 20% - (1e013b1) - hollingv
- (**ui**) add organization placeholder image to org card - (e48c8dd) - hollingv
- improve kb extraction quality by targeting content elements only - (34a8b2e) - hollingv
#### Bug Fixes
- adjust the test to correct ai mistake - (6c09db1) - hollingv
#### Documentation
- begin use of Bodily Integrity Commons naming - (2175bc9) - hollingv
#### Continuous Integration
- run 'make test' in pre-push hook to block broken pushes - (52aa0e8) - hollingv

- - -

## v0.3.1 - 2026-08-06
#### Bug Fixes
- (**ci.yaml**) ensure tags are fetched even if cached - (b08e90a) - hollingv
- cog toml should have tag_prefix = 'v' - (ee4c7ae) - hollingv
- ignore merge commits running cog - (62df321) - hollingv
- adjust hooks and cog check in Makefile - (4bfaa81) - hollingv

- - -

## [v0.3.0](https://github.com/IntactGlobal/ig_cli/compare/24762f81af8a84092746e094f2f697651b959a45..v0.3.0) - 2026-08-05
#### Features
- (**ui**) add revolving sample questions to the AI Ask - ([c0338b1](https://github.com/IntactGlobal/ig_cli/commit/c0338b1ef0cdefedf72cbdaf528d637774b079ef)) - hollingv
- improve kb search quality with paragraph-level chunking - ([043b6f2](https://github.com/IntactGlobal/ig_cli/commit/043b6f283567e91d9706f038be20ab5f65297d4e)) - hollingv
- home page Ask prompt is always on the right - ([f1a5e62](https://github.com/IntactGlobal/ig_cli/commit/f1a5e6235a498b6cd4c45bb541d3b054687842ef)) - hollingv
- add hyperlinked SiteName on nav bar - ([986de6c](https://github.com/IntactGlobal/ig_cli/commit/986de6c6aa0eb248234af9bec90b6f798234090d)) - hollingv
#### Documentation
- add readme - ([db83f5f](https://github.com/IntactGlobal/ig_cli/commit/db83f5fe27d6c374949dbc11a7e1d72723fcd651)) - hollingv
- ask.js and server.go should mirror each other - ([3006ab1](https://github.com/IntactGlobal/ig_cli/commit/3006ab1047e579a3a976c3b56da5f787c213cf17)) - hollingv
#### Refactoring
- remove duplicated server*.go files - ([24762f8](https://github.com/IntactGlobal/ig_cli/commit/24762f81af8a84092746e094f2f697651b959a45)) - hollingv

- - -

## [v0.2.0](https://github.com/IntactGlobal/ig_cli/compare/8f3fcad815023f15c56c2a77ad3fca02bf072379..v0.2.0) - 2026-08-04
#### Features
- (**ask.js**) catch Ask/submit error messages from Cloudflare - ([bfbe8de](https://github.com/IntactGlobal/ig_cli/commit/bfbe8de0a8fe29947720532fba8fcae943b429c6)) - hollingv
- increase font on Ask/submit response - ([49eb987](https://github.com/IntactGlobal/ig_cli/commit/49eb987c0f85cdc93f386ada547a221c7a0c6ed4)) - hollingv
- add stronger prompt wording and add disclaimer - ([9068804](https://github.com/IntactGlobal/ig_cli/commit/9068804d8d320237f31ba65e5906736d2422fa8b)) - hollingv
- update AI model to @cf/meta/llama-3.1-8b-instruct-fast - ([5d35ce3](https://github.com/IntactGlobal/ig_cli/commit/5d35ce39c495462be1ba29c950717aa2d769fac5)) - hollingv
- add keyword extraction and scoring to Ask search - ([a45e80d](https://github.com/IntactGlobal/ig_cli/commit/a45e80db85d671033e7b27e1022443056b2a863b)) - hollingv
- enable raw kb responses via cloudflare api calls - ([ac2a870](https://github.com/IntactGlobal/ig_cli/commit/ac2a87037293d754aaee4fa8d046ce0efc892d14)) - hollingv
- change "Visit Site" to be blue like other buttons - ([3fe3fdf](https://github.com/IntactGlobal/ig_cli/commit/3fe3fdfadc3040c4956726c3db84a34ad955b051)) - hollingv
- add new KBURLs based on suggestions from Claude Sonnet - ([2e359db](https://github.com/IntactGlobal/ig_cli/commit/2e359db161cf4d7a358865d33e3939113529f219)) - hollingv
- add faq page with 3 questions - ([685d002](https://github.com/IntactGlobal/ig_cli/commit/685d00201af845a986ccb8d9aa63ed799a22f3f3)) - hollingv
- add html table to Ask response with source - ([2fdf898](https://github.com/IntactGlobal/ig_cli/commit/2fdf8984b1387f877a06b1c61a77199ab2b04d0e)) - hollingv
- add list of KBURLs for each organization - ([2727c8a](https://github.com/IntactGlobal/ig_cli/commit/2727c8a3d74199e84c79b0ad8e05b2e47675f415)) - hollingv
- new knowledge build command returning site/kb for commit - ([f683f75](https://github.com/IntactGlobal/ig_cli/commit/f683f75aa8b97b3566be37581df900b1c10f0b94)) - hollingv
- create knowledge base with site url on 'gacli kb-build' - ([4b698a7](https://github.com/IntactGlobal/ig_cli/commit/4b698a7bbc87d68720f14709363162d0bf6bac64)) - hollingv
- add kb-build command as stubbed command - ([8f3fcad](https://github.com/IntactGlobal/ig_cli/commit/8f3fcad815023f15c56c2a77ad3fca02bf072379)) - hollingv
#### Bug Fixes
- use kb manifest to enable Ask on Cloudflare Pages - ([3607048](https://github.com/IntactGlobal/ig_cli/commit/36070485a80de82c9607046bf90c708e5a5f24d0)) - hollingv
- kill the server process after test target ends - ([6c1d57b](https://github.com/IntactGlobal/ig_cli/commit/6c1d57b72c2a6cdb0a09f26df482254d2d114c96)) - hollingv
#### Refactoring
- write site/kb/manifest.json in human-readable form - ([a616054](https://github.com/IntactGlobal/ig_cli/commit/a616054239e0b2f7d971a1d687a4d6ccf105d6e8)) - hollingv

- - -

## [v0.1.2](https://github.com/IntactGlobal/ig_cli/compare/e29c9eafaf99cd008b734878f7e9cf664824389e..v0.1.2) - 2026-08-03
#### Bug Fixes
- (**ci.yaml**) fetch full history including tags - ([e29c9ea](https://github.com/IntactGlobal/ig_cli/commit/e29c9eafaf99cd008b734878f7e9cf664824389e)) - hollingv

- - -

## [v0.1.1](https://github.com/IntactGlobal/ig_cli/compare/f49271ed40ebe1882498df660413648957c5077b..v0.1.1) - 2026-08-03
#### Bug Fixes
- (**Makefile**) add debug of APP_TAG - ([f49271e](https://github.com/IntactGlobal/ig_cli/commit/f49271ed40ebe1882498df660413648957c5077b)) - hollingv

- - -

## [v0.1.0](https://github.com/IntactGlobal/ig_cli/compare/aa545df65efcc6bf41a514634ae895c85112fa6d..v0.1.0) - 2026-08-03
#### Features
- each nav link is its own page - ([493ff17](https://github.com/IntactGlobal/ig_cli/commit/493ff174e611c6d01751009b92987a71bb7f2141)) - hollingv
- add Home nav bar link with tigher spacing - ([a22bd48](https://github.com/IntactGlobal/ig_cli/commit/a22bd48d36b9c5064e3bb0cd4ed4e82ce95fa503)) - hollingv
- nav bar links stay visible at half-size - ([4f1cb0c](https://github.com/IntactGlobal/ig_cli/commit/4f1cb0caf0397ed7f02dc6ae484e894fbb59b4d3)) - hollingv
- add a mission page and include on main navigation - ([78f8cad](https://github.com/IntactGlobal/ig_cli/commit/78f8cadaf6dbcf23d798fddf840ae891c57f85a7)) - hollingv
- add version to the hamburger list of options - ([4d3d52b](https://github.com/IntactGlobal/ig_cli/commit/4d3d52bf685ea04d8412739f585e0c58dc8065ba)) - hollingv
- introduce server side code and devel deployment - ([7ea5898](https://github.com/IntactGlobal/ig_cli/commit/7ea58985574f73541bcf60d8108bff03455977a4)) - hollingv
- reorder and correct the organization list - ([85ee681](https://github.com/IntactGlobal/ig_cli/commit/85ee68134f0a67ce9a7ace9744d1d9739f5737fa)) - hollingv
- add better card imagery and AI prompt form - ([04fa3be](https://github.com/IntactGlobal/ig_cli/commit/04fa3be81b44900892d9fc27214c068a7c5d6855)) - hollingv
- add blue-pink buttons for organizations - ([c6e892d](https://github.com/IntactGlobal/ig_cli/commit/c6e892dacef8eaef7347db97a2c974ffcc3c7ddc)) - hollingv
- imroved button for each organization - ([1ca17b1](https://github.com/IntactGlobal/ig_cli/commit/1ca17b1703daf0b45990598865f9535018cfaf45)) - hollingv
- improved UI with hamburger, const site and more orgs - ([21b41cb](https://github.com/IntactGlobal/ig_cli/commit/21b41cb2984b4961c3e9ef04aba3099628a217a9)) - hollingv
- html templating and css style sheet - ([4a4fe4d](https://github.com/IntactGlobal/ig_cli/commit/4a4fe4d8bdeec35ae2e84bcd2bf78a1157b886f7)) - hollingv
- introduce gacli and organization.yaml for future - ([b8b96e1](https://github.com/IntactGlobal/ig_cli/commit/b8b96e12ac04da6b3a30cf278f2cab7e0259cc3f)) - hollingv
- improve visual layout for large monitors - ([8946868](https://github.com/IntactGlobal/ig_cli/commit/894686800cd2e140ae3da8e59a6e4bdb0bb932f6)) - hollingv
- add much better hero image - ([58c9e68](https://github.com/IntactGlobal/ig_cli/commit/58c9e6824811430fdf2daa9760dc7b2c22fde98d)) - hollingv
- make site more modern looking on the index.html - ([a8492dd](https://github.com/IntactGlobal/ig_cli/commit/a8492dd103ff7cb7489899567564ce2bb26e483a)) - hollingv
#### Bug Fixes
- (**Makefile**) remove reference to publication - ([18d05cc](https://github.com/IntactGlobal/ig_cli/commit/18d05cc6eccdadba37553753e38bd44429bad505)) - hollingv
- (**integ_test.go**) look for orgs on organizations.html - ([8d2d9e7](https://github.com/IntactGlobal/ig_cli/commit/8d2d9e75cab357769613f8dec64e19a0b85ed3b0)) - hollingv
- remove duplicated NOCIRC org - ([2f8ce90](https://github.com/IntactGlobal/ig_cli/commit/2f8ce901353681f9f11e0fdb0c4ce024cace60dd)) - hollingv
- integ tests wait for site up - ([5b9209b](https://github.com/IntactGlobal/ig_cli/commit/5b9209ba9ee433cc38316715e611faf2da995b00)) - hollingv
- fixed links and css naming in addition to cards layout - ([5f2b043](https://github.com/IntactGlobal/ig_cli/commit/5f2b04374c402cbfbdfa22a44d105b3ce8281866)) - hollingv
- include the cmd/gacli dir - ([222cc55](https://github.com/IntactGlobal/ig_cli/commit/222cc5568f55596bdab8d1b23fa4af4790abc79f)) - hollingv
- reduce size of baby.jpg - ([aa545df](https://github.com/IntactGlobal/ig_cli/commit/aa545df65efcc6bf41a514634ae895c85112fa6d)) - hollingv
#### Documentation
- better wording on intact global - ([68053f9](https://github.com/IntactGlobal/ig_cli/commit/68053f9bd84fb18c093a766114274ab4eec92bdd)) - hollingv
- better wording on home page - ([d301499](https://github.com/IntactGlobal/ig_cli/commit/d3014990abca4d15b38647ba064ef4c63e9e7a0c)) - hollingv
- change title page - ([d869cf8](https://github.com/IntactGlobal/ig_cli/commit/d869cf8d529ec82ab875f15e3b4f7ac8198905d0)) - hollingv
#### Tests
- add unit and integration test infrastructure - ([cc6db33](https://github.com/IntactGlobal/ig_cli/commit/cc6db339c0b1309e589974b1e058e0009424baad)) - hollingv
#### Continuous Integration
- add branch name to the html footer - ([3fee3ea](https://github.com/IntactGlobal/ig_cli/commit/3fee3eadfbab92d368aadc164e6dbc39041c0c35)) - hollingv
- combine the build and deploy into 1 step - ([273cd2f](https://github.com/IntactGlobal/ig_cli/commit/273cd2f574006bbb9f37ffa6a59b4aa116161d41)) - hollingv
- inject the Makefile's APP_TAG into index.html - ([999308c](https://github.com/IntactGlobal/ig_cli/commit/999308c554ec8bacd9235058eb94cbbec20f65ca)) - hollingv
#### Refactoring
- query templates instead of hardcoding - ([2ab2a36](https://github.com/IntactGlobal/ig_cli/commit/2ab2a361e5c03d01e735940866004c8faa4221f3)) - hollingv
- rename the gacli 'html' to 'site' - ([673a84f](https://github.com/IntactGlobal/ig_cli/commit/673a84f49fd47d3f3f37970bc819307851a3b62e)) - hollingv
- remove dead ./content dir - ([1d1378b](https://github.com/IntactGlobal/ig_cli/commit/1d1378b41313f10603c8b1dd632498bab328d32b)) - hollingv
- use src directory for source code - ([fa8a0ff](https://github.com/IntactGlobal/ig_cli/commit/fa8a0ff9f6eeebbd837290eb36394374d9bac2ab)) - hollingv

- - -

Changelog generated by [cocogitto](https://github.com/cocogitto/cocogitto).