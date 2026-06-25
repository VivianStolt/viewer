let cart = [];

function addToCart(id) {
  if (cart.length >= 3) {
    alert("You can compare a maximum of 3 items at a time.")
    return
  }

  if (cart.includes(id)) {
    alert("You've already added this car!")
    return
  }

  cart.push(id)
}
