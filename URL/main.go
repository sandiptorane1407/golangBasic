package main

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

func main() {

	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	respChan := make(chan bool)
	urls := []string{"https://conversionizers.com",
		"https://aureatelabs.com/",
		"www.rioautoparts.com",
		"https://amelioratedigitalconsultancy.com/",
		"linkedin.com/in/g-a-gelis-580069240",
		"https://precious-cactus.com/",
		"https://med-angels.com/",
		"https://sfre.vn/",
		"Www.silvermounataininc.com",
		"www.tazapay.com",
		"pointhub.net",
		"www.hairoriginals.in",
		"www.oneworlddestination.com",
		"https://moogold.com",
		"Shivamexpo.com",
		"www.royplastic.com",
		"http://www.plentygoodsale.com",
		"https://www.trivo.in/",
		"https://thevincentmedia.com/",
		"www.marketwicks.com",
		"https://www.huptechweb.com/",
		"www.diviandecor.com",
		"https://brightchamps.com/",
		"www.itailor.com",
		"www.rilganetworks.com",
		"https://www.refrens.com",
		"https://nlptraining.vn/",
		"WWW.CRAZYPRODUCTZ.COM",
		"https://tutorbin.com/",
		"www.hswholesaleonline.com",
		"asdfg.com",
		"https://www.emergent-ventures.com/",
		"www.growthassist.co",
		"https://pavami.net/",
		"https://mazeinfocomsolutions.com",
		"https://digicodes.in",
		"roseliveslove.com",
		"www.google.com",
		"gemsfromjaipur.com",
		"www.unifoxglobal.com",
		"www.dattanibookagency.in",
		"https://derma-solution.com/",
		"www.tazapay.com",
		"https://www.bestway2india.com",
		"https://topazinfotech.com/",
		"https://classplusapp.com/",
		"silverandgem.com",
		"www.acecosm.com",
		"www.cspillai.com",
		"maisondalabua.com",
		"www.uplers.com",
		"https://sujniindia.com/",
		"http://www.myassignmentservices.com",
		"www.labitems.co.in",
		"https://www.instagram.com/mundomining/",
		"https://www.researchdive.com/",
		"coins.com",
		"xoxoday.com",
		"www.farmsonbiotech.com",
		"www.indiaagrovision.com",
		"http://www.softtechwebsolution.in/",
		"www.bespokeplush.com",
		"https://web.classplusapp.com/newApp/store/course/220939?section=overview",
		"www.Metycle.com",
		"https://market4gamers.com/",
		"https://www.simpaisa.com/",
		"www.gamepoint.club",
		"https://skillmaking.com",
		"www.sleekinfosolutions.com",
		"https://www.A1future.com",
		"https://premiumkey.co",
		"www.ahgemsjewelry.com",
		"Https://wa.me/message/VLRKKA66z7ygj1",
		"https://www.indiamart.com/archie-enterprise-gujarat/",
		"www.log2base2.com",
		"www.naapbooks.com",
		"https://hireanerd.net",
		"www.powermaxxlube.com",
		"https://www.indiamart.com/goonshopping/",
		"https://www.indiamart.com/soltherm-energy-solutions-private-limited/products-and-services.html",
		"www.daebak.co",
		"https://www.kalastuteeindia.com/",
		"Www.goldencv.co.uk",
		"warrenspharmacy.com",
		"www.indianconsigners.com",
		"https://www.pcsmartapp.com/",
		"www.hillsonshoes.com",
		"www.detourafrica.co.za",
		"https://ngn-netacad.com/",
		"www.techsystems.co.in",
		"https://www.refratexindia.com/",
		"Www.Newbestshop.Com",
		"https://fantomiptv.wixsite.com/fantomtv",
		"https://82e.com",
		"tr.in",
		"https://www.indiamart.com/lakitdistributors/profile.html",
		"www.anandcrafts.com",
		"www.bio-front.com",
		"https://www.indiamart.com/pari-hair-solutions/",
		"www.pmtinfosoft.com",
		"https://www.indiamart.com/printerink/",
		"https://www.indiamart.com/sports-junction/",
		"https://bisc.edu.vn/",
		"https://www.ksolves.com/",
		"www.mahalaxmienterprises.net",
		"www.yellowretail.com",
		"www.test.com",
		"www.leromaorganics.com",
		"www.cultorstudio.com",
		"www.bmc-sgp.com",
		"https://www.indiamart.com/huzefainternational/",
		"ahotua.com",
		"http://prodigyglassllc.com",
		"www.fishlike.net",
		"www.dharaagency.com;https://www.indiamart.com/dharaagency/",
		"www.ascendinternational.co",
		"www.adzglobe.com",
		"a@b.com",
		"classplus.co",
		"www.Awadhoverseas.com",
		"https://vocalnet.sg",
		"https://rajjakshaikh.wixsite.com/website",
		"www.progmattic.com",
		"https://ngn-netacad.com/"}
	for _, u := range urls {
		wg.Add(1)
		go func(website string, wg *sync.WaitGroup, mu *sync.Mutex, resp chan bool) {
			defer wg.Done()

			resp <- isValidURL(website, mu)
		}(u, &wg, &mu, respChan)
	}

	go func() {
		wg.Wait()
		close(respChan)
	}()

	var count int
	for r := range respChan {
		fmt.Println("received data", r)
		if r {
			count++
		}
	}

	fmt.Println("total time:", time.Now().UnixMilli()-start.UnixMilli())
	fmt.Println("total time:", time.Now().Unix()-start.Unix())
	fmt.Println("total valid websites:", count)
	fmt.Println("total invalid websites:", len(urls)-count)

}

func isValidURL(webURL string, mu *sync.Mutex) bool {
	webURL = strings.TrimSpace(strings.ToLower(webURL))

	// add prefix http:// to url for validation
	switch {
	case strings.HasPrefix(webURL, "http://"), strings.HasPrefix(webURL, "https://"):
		// this is valid case Please don't remove
	default:
		webURL = "http://" + strings.TrimPrefix(webURL, "www.") // some website give errors with status code 403 for www. prefix. just trim and add http://
	}

	u, err := url.Parse(webURL)
	if err != nil {
		fmt.Println(err, "invalid url:", webURL)
		return false
	}

	fmt.Println("host", u.Host)

	conn, err := net.DialTimeout("tcp", u.Host+":https", time.Second*10) //nolint:gosec // ignore getting Potential HTTP request made with variable url
	// conn, err := http.Get(webURL) //nolint:gosec // ignore getting Potential HTTP request made with variable url
	if err != nil {
		log.Println(err, "error validating url:", webURL)
		return false
	}

	defer conn.Close()

	log.Println(webURL, "is valid")

	return true
}
