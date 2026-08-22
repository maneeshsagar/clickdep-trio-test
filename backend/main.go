package main
import ("log";"net/http";"os")
func main() {
	port := os.Getenv("PORT"); if port == "" { port = "8080" }
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("backend ok")) })
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
