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
  updateCart(cart.length)
}

function updateCart(amount) {
  document.getElementById("cart-contents").innerHTML = "";
  for (var i in cart) {
    document.getElementById("cart-contents").innerHTML += `${cart[i]} `;
  }

  document.getElementById("cart-count").innerHTML = amount + "/3";
}

function getCartItems() {
  return cart
}
